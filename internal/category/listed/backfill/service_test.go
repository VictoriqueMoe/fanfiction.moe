package backfill

import (
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var (
	frieren   = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "52991"}
	gosick    = model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "8425"}
	berserk   = model.ExternalRef{Kind: model.ExternalKindManga, ExternalID: "30002"}
	bookDune  = model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "OL893415W"}
	comicSaga = model.ExternalRef{Kind: model.ExternalKindComic, ExternalID: "Q3790673"}
	spiderMan = model.ExternalRef{Kind: model.ExternalKindComicCharacter, ExternalID: "Q79037"}
)

func newTestService(t *testing.T) (*service, *repository.MockListedRepository, *listed.MockService) {
	t.Helper()

	repo := repository.NewMockListedRepository(t)
	listedSvc := listed.NewMockService(t)

	return NewService(repo, listedSvc).(*service), repo, listedSvc
}

func TestFill_FillsEveryKindWithItsMostPopularTitles(t *testing.T) {
	// given
	svc, repo, listedSvc := newTestService(t)
	repo.EXPECT().AnyQueued(mock.Anything, "anime").Return(false, nil)
	repo.EXPECT().AnyQueued(mock.Anything, "books").Return(false, nil)
	repo.EXPECT().AnyQueued(mock.Anything, "comics").Return(false, nil)
	repo.EXPECT().ListUnfetched(mock.Anything, model.ExternalKindAnime, batchSize).Return([]model.ExternalRef{frieren, gosick}, nil)
	repo.EXPECT().ListUnfetched(mock.Anything, model.ExternalKindManga, batchSize).Return([]model.ExternalRef{berserk}, nil)
	repo.EXPECT().ListUnfetched(mock.Anything, model.ExternalKindBook, batchSize).Return([]model.ExternalRef{bookDune}, nil)
	repo.EXPECT().ListUnfetched(mock.Anything, model.ExternalKindComic, batchSize).Return([]model.ExternalRef{comicSaga}, nil)
	repo.EXPECT().ListUnfetched(mock.Anything, model.ExternalKindComicCharacter, comicVineBatch).Return([]model.ExternalRef{spiderMan}, nil)
	listedSvc.EXPECT().FetchTitles(mock.Anything, []model.ExternalRef{frieren, gosick}).Return(nil)
	listedSvc.EXPECT().FetchTitles(mock.Anything, []model.ExternalRef{berserk}).Return(nil)
	listedSvc.EXPECT().FetchTitles(mock.Anything, []model.ExternalRef{bookDune}).Return(nil)
	listedSvc.EXPECT().FetchTitles(mock.Anything, []model.ExternalRef{comicSaga}).Return(nil)
	listedSvc.EXPECT().FetchTitles(mock.Anything, []model.ExternalRef{spiderMan}).Return(nil)
	repo.EXPECT().CountTitles(mock.Anything).Return(nil, nil)

	// when
	filled, err := svc.Fill(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 6, filled)
}

func TestFill_ReportsHowFarEachKindHasGot(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	repo.EXPECT().AnyQueued(mock.Anything, mock.Anything).Return(true, nil)
	repo.EXPECT().CountTitles(mock.Anything).Return([]model.ExternalTitleCounts{{Kind: model.ExternalKindAnime, Fetched: 120, Queued: 3, Unfetched: 24000}}, nil)

	// when
	_, err := svc.Fill(context.Background())

	// then every kind is reported, with nothing for a kind that has no titles yet
	require.NoError(t, err)
	assert.Equal(t, 120.0, testutil.ToFloat64(titles.WithLabelValues("anime", stateFetched)))
	assert.Equal(t, 3.0, testutil.ToFloat64(titles.WithLabelValues("anime", stateQueued)))
	assert.Equal(t, 24000.0, testutil.ToFloat64(titles.WithLabelValues("anime", stateUnfetched)))
	assert.Zero(t, testutil.ToFloat64(titles.WithLabelValues("book", stateFetched)))
}

func TestFill_LeavesTheSourceToWritersWhileAnyoneIsWaitingOnIt(t *testing.T) {
	// given a writer's pick of each media type is queued
	svc, repo, _ := newTestService(t)
	repo.EXPECT().AnyQueued(mock.Anything, mock.Anything).Return(true, nil)
	repo.EXPECT().CountTitles(mock.Anything).Return(nil, nil)
	skipped := testutil.ToFloat64(fillSkipped.WithLabelValues("anime"))

	// when
	filled, err := svc.Fill(context.Background())

	// then nothing is filled this time, and the skip is counted
	require.NoError(t, err)
	assert.Zero(t, filled)
	assert.Equal(t, skipped+1, testutil.ToFloat64(fillSkipped.WithLabelValues("anime")))
}

func TestFill_ReportsAFetchThatFailedAndStillCountsTitles(t *testing.T) {
	// given the anime source is down, and writers are waiting on books
	svc, repo, listedSvc := newTestService(t)
	repo.EXPECT().AnyQueued(mock.Anything, "anime").Return(false, nil)
	repo.EXPECT().AnyQueued(mock.Anything, "books").Return(true, nil)
	repo.EXPECT().AnyQueued(mock.Anything, "comics").Return(true, nil)
	repo.EXPECT().ListUnfetched(mock.Anything, model.ExternalKindAnime, batchSize).Return([]model.ExternalRef{frieren}, nil)
	repo.EXPECT().ListUnfetched(mock.Anything, model.ExternalKindManga, batchSize).Return([]model.ExternalRef{berserk}, nil)
	listedSvc.EXPECT().FetchTitles(mock.Anything, []model.ExternalRef{frieren}).Return(errors.New("anilist is down"))
	listedSvc.EXPECT().FetchTitles(mock.Anything, []model.ExternalRef{berserk}).Return(nil)
	repo.EXPECT().CountTitles(mock.Anything).Return([]model.ExternalTitleCounts{{Kind: model.ExternalKindAnime, Unfetched: 24000}}, nil)

	// when
	filled, err := svc.Fill(context.Background())

	// then the failure is reported, the kind that worked still counts, and the counts are up to date
	assert.Error(t, err)
	assert.Equal(t, 1, filled)
	assert.Equal(t, 24000.0, testutil.ToFloat64(titles.WithLabelValues("anime", stateUnfetched)))
}
