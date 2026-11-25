package series

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo      *repository.MockSeriesRepository
		fanfics   *repository.MockFanficRepository
		stories   *fanfic.MockService
		subscribe *subscription.MockService
		blocks    *block.MockService
		uploads   *upload.MockService
		settings  *settings.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:      repository.NewMockSeriesRepository(t),
		fanfics:   repository.NewMockFanficRepository(t),
		stories:   fanfic.NewMockService(t),
		subscribe: subscription.NewMockService(t),
		blocks:    block.NewMockService(t),
		uploads:   upload.NewMockService(t),
		settings:  settings.NewMockService(t),
	}

	return NewService(m.repo, m.fanfics, m.stories, m.subscribe, m.blocks, m.uploads, m.settings).(*service), m
}

func TestCreate_NeedsATitle(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), dto.SeriesRequest{Title: "   "})

	// then
	assert.ErrorIs(t, err, ErrEmptyTitle)
}

func TestAddStory_RefusesAnotherAuthorsStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Title: "Lanterns"}
	story := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, Status: "complete"}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	err := svc.AddStory(context.Background(), found.ID, owner, story.ID)

	// then
	assert.ErrorIs(t, err, ErrNotStoryAuthor)
}

func TestAddStory_RefusesAnAnonymousStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Title: "Lanterns"}
	story := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Status: "complete", Anonymous: true}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	err := svc.AddStory(context.Background(), found.ID, owner, story.ID)

	// then AddFanfic is never expected, so the mock fails the test if it is stored
	assert.ErrorIs(t, err, ErrAnonymousStory)
}

func TestAddStory_TellsNoSeriesSubscriberAboutAnUnlistedStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Title: "Lanterns"}
	story := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Status: "complete", Visibility: "unlisted"}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.repo.EXPECT().AddFanfic(mock.Anything, spec.SeriesFanficRef{SeriesID: found.ID, FanficID: story.ID}).Return(true, nil)

	// when
	err := svc.AddStory(context.Background(), found.ID, owner, story.ID)

	// then SeriesGrew is never expected, so the mock fails the test if subscribers are told
	require.NoError(t, err)
}

func TestAddStory_RefusesSomeoneWhoDoesNotOwnTheSeries(t *testing.T) {
	// given
	svc, m := newTestService(t)
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)

	// when
	err := svc.AddStory(context.Background(), found.ID, uuid.New(), uuid.New())

	// then
	assert.ErrorIs(t, err, ErrNotOwner)
}

func TestAddStory_TellsSeriesSubscribersAboutAPostedStory(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Title: "Lanterns", FanficIDs: []uuid.UUID{uuid.New()}}
	story := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Status: "in_progress", Title: "The Third Lamp"}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.repo.EXPECT().AddFanfic(mock.Anything, spec.SeriesFanficRef{SeriesID: found.ID, FanficID: story.ID}).Return(true, nil)
	m.subscribe.EXPECT().SeriesGrew(mock.Anything, found.ID, "Lanterns", subscription.StoryRef{ID: story.ID, AuthorID: owner, Title: "The Third Lamp"}).Return()

	// when
	err := svc.AddStory(context.Background(), found.ID, owner, story.ID)

	// then
	require.NoError(t, err)
}

func TestAddStory_KeepsQuietAboutADraft(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}}
	story := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Status: model.FanficStatusDraft}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.repo.EXPECT().AddFanfic(mock.Anything, mock.Anything).Return(true, nil)

	// when
	err := svc.AddStory(context.Background(), found.ID, owner, story.ID)

	// then no subscriber call is expected
	require.NoError(t, err)
}

func TestReorder_NeedsEveryStoryExactlyOnce(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	first, second := uuid.New(), uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, FanficIDs: []uuid.UUID{first, second}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)

	// when
	err := svc.Reorder(context.Background(), found.ID, owner, []uuid.UUID{first, first})

	// then
	assert.ErrorIs(t, err, ErrOrderMismatch)
}

func TestReorder_SavesTheNewOrder(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	first, second := uuid.New(), uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, FanficIDs: []uuid.UUID{first, second}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.repo.EXPECT().Reorder(mock.Anything, spec.SeriesOrder{SeriesID: found.ID, FanficIDs: []uuid.UUID{second, first}}).Return(nil)

	// when
	err := svc.Reorder(context.Background(), found.ID, owner, []uuid.UUID{second, first})

	// then
	require.NoError(t, err)
}

func TestGet_HidesASeriesWhoseStoriesTheViewerCannotSee(t *testing.T) {
	// given
	svc, m := newTestService(t)
	viewer := spec.Reader{ID: uuid.New()}
	draft := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, FanficIDs: []uuid.UUID{draft}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.stories.EXPECT().ListFanficsByIDs(mock.Anything, viewer, []uuid.UUID{draft}).Return([]dto.FanficResponse{}, nil)
	m.stories.EXPECT().CountHiddenByIDs(mock.Anything, viewer, []uuid.UUID{draft}).Return(0, nil)

	// when
	_, err := svc.Get(context.Background(), found.ID, viewer)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGet_ShowsASeriesWhoseStoriesAreAllHiddenByTheReadersFilters(t *testing.T) {
	// given both parts are in a language the reader hides
	svc, m := newTestService(t)
	viewer := spec.Reader{ID: uuid.New(), Languages: []string{"en"}}
	parts := []uuid.UUID{uuid.New(), uuid.New()}
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, FanficIDs: parts}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.stories.EXPECT().ListFanficsByIDs(mock.Anything, viewer, parts).Return([]dto.FanficResponse{}, nil)
	m.stories.EXPECT().CountHiddenByIDs(mock.Anything, viewer, parts).Return(2, nil)

	// when
	got, err := svc.Get(context.Background(), found.ID, viewer)

	// then
	require.NoError(t, err)
	assert.Equal(t, 0, got.StoryCount)
	assert.Equal(t, 2, got.HiddenCount)
}

func TestListByUser_CountsEachSeriesForTheReader(t *testing.T) {
	// given a reader who blocked one author
	svc, m := newTestService(t)
	author := uuid.New()
	viewer := spec.Reader{ID: uuid.New(), HidesMature: true}
	blocked := []uuid.UUID{uuid.New()}
	m.blocks.EXPECT().GetBlockedIDs(mock.Anything, viewer.ID).Return(blocked, nil)
	m.repo.EXPECT().ListByUser(mock.Anything, spec.SeriesListing{UserID: author, Reader: viewer, ExcludeUserIDs: blocked, Limit: 20}).
		Return([]model.Series{{ID: uuid.New(), Title: "The Grey Wolf", StoryCount: 3, HiddenCount: 1}}, 1, nil)

	// when
	got, err := svc.ListByUser(context.Background(), author, viewer, "", bounds.NewPage(20, 0))

	// then
	require.NoError(t, err)
	require.Len(t, got.Series, 1)
	assert.Equal(t, 3, got.Series[0].StoryCount)
	assert.Equal(t, 1, got.Series[0].HiddenCount)
}

func TestGet_ReportsAMissingSeries(t *testing.T) {
	// given
	svc, m := newTestService(t)
	id := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, id).Return(nil, daoerr.ErrNotFound)

	// when
	_, err := svc.Get(context.Background(), id, spec.Reader{})

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestUploadCover_SwapsInTheNewCoverAndDeletesTheOldOne(t *testing.T) {
	// given a series that already has a cover
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Cover: model.Image{URL: "/uploads/series/old.webp"}}
	file := strings.NewReader("picture")
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.settings.EXPECT().GetInt(mock.Anything, config.SettingMaxImageSize).Return(5 << 20)
	m.uploads.EXPECT().SaveImage(mock.Anything, coverSubDir, mock.Anything, int64(7), int64(5<<20), file).Return("/uploads/series/new.webp", nil)
	m.repo.EXPECT().UpdateCover(mock.Anything, spec.SeriesCoverUpdate{ID: found.ID, ImageURL: "/uploads/series/new.webp"}).Return(nil)
	m.uploads.EXPECT().Delete([]string{"/uploads/series/old.webp"}).Return()

	// when
	got, err := svc.UploadCover(context.Background(), found.ID, owner, 7, file)

	// then
	require.NoError(t, err)
	assert.Equal(t, "/uploads/series/new.webp", got)
}

func TestUploadCover_DeletesTheNewPictureWhenItCannotBeKept(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.settings.EXPECT().GetInt(mock.Anything, config.SettingMaxImageSize).Return(5 << 20)
	m.uploads.EXPECT().SaveImage(mock.Anything, coverSubDir, mock.Anything, int64(7), int64(5<<20), mock.Anything).Return("/uploads/series/new.webp", nil)
	m.repo.EXPECT().UpdateCover(mock.Anything, spec.SeriesCoverUpdate{ID: found.ID, ImageURL: "/uploads/series/new.webp"}).Return(errors.New("database down"))
	m.uploads.EXPECT().Delete([]string{"/uploads/series/new.webp"}).Return()

	// when
	_, err := svc.UploadCover(context.Background(), found.ID, owner, 7, strings.NewReader("picture"))

	// then
	require.Error(t, err)
}

func TestUploadCover_RefusesSomeoneWhoDoesNotOwnTheSeries(t *testing.T) {
	// given
	svc, m := newTestService(t)
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)

	// when
	_, err := svc.UploadCover(context.Background(), found.ID, uuid.New(), 7, strings.NewReader("picture"))

	// then nothing is stored, which the strict mocks enforce
	assert.ErrorIs(t, err, ErrNotOwner)
}

func TestRemoveCover_ClearsTheCoverAndDeletesItsFile(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Cover: model.Image{URL: "/uploads/series/old.webp"}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.repo.EXPECT().UpdateCover(mock.Anything, spec.SeriesCoverUpdate{ID: found.ID}).Return(nil)
	m.uploads.EXPECT().Delete([]string{"/uploads/series/old.webp"}).Return()

	// when
	err := svc.RemoveCover(context.Background(), found.ID, owner)

	// then
	require.NoError(t, err)
}

func TestDelete_TakesTheCoverFileWithTheSeries(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Cover: model.Image{URL: "/uploads/series/old.webp"}}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.repo.EXPECT().Delete(mock.Anything, found.ID).Return(nil)
	m.uploads.EXPECT().Delete([]string{"/uploads/series/old.webp"}).Return()

	// when
	err := svc.Delete(context.Background(), found.ID, owner)

	// then
	require.NoError(t, err)
}
