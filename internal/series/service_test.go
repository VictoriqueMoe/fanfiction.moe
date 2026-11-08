package series

import (
	"context"
	"testing"

	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/subscription"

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
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:      repository.NewMockSeriesRepository(t),
		fanfics:   repository.NewMockFanficRepository(t),
		stories:   fanfic.NewMockService(t),
		subscribe: subscription.NewMockService(t),
	}

	return NewService(m.repo, m.fanfics, m.stories, m.subscribe).(*service), m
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
	story := &model.Fanfic{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, Status: "complete"}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	err := svc.AddStory(context.Background(), found.ID, owner, story.ID)

	// then
	assert.ErrorIs(t, err, ErrNotStoryAuthor)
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
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Title: "Lanterns"}
	story := &model.Fanfic{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Status: "in_progress", Title: "The Third Lamp"}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.repo.EXPECT().ListFanficIDs(mock.Anything, found.ID).Return([]uuid.UUID{uuid.New()}, nil)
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
	story := &model.Fanfic{ID: uuid.New(), Author: model.UserSummary{ID: owner}, Status: draftStatus}
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.repo.EXPECT().ListFanficIDs(mock.Anything, found.ID).Return(nil, nil)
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
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}}
	first, second := uuid.New(), uuid.New()
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.repo.EXPECT().ListFanficIDs(mock.Anything, found.ID).Return([]uuid.UUID{first, second}, nil)

	// when
	err := svc.Reorder(context.Background(), found.ID, owner, []uuid.UUID{first, first})

	// then
	assert.ErrorIs(t, err, ErrOrderMismatch)
}

func TestReorder_SavesTheNewOrder(t *testing.T) {
	// given
	svc, m := newTestService(t)
	owner := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: owner}}
	first, second := uuid.New(), uuid.New()
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.repo.EXPECT().ListFanficIDs(mock.Anything, found.ID).Return([]uuid.UUID{first, second}, nil)
	m.repo.EXPECT().Reorder(mock.Anything, spec.SeriesOrder{SeriesID: found.ID, FanficIDs: []uuid.UUID{second, first}}).Return(nil)

	// when
	err := svc.Reorder(context.Background(), found.ID, owner, []uuid.UUID{second, first})

	// then
	require.NoError(t, err)
}

func TestGet_HidesASeriesWhoseStoriesTheViewerCannotSee(t *testing.T) {
	// given
	svc, m := newTestService(t)
	viewer := uuid.New()
	found := &model.Series{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}}
	draft := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, found.ID).Return(found, nil)
	m.repo.EXPECT().ListFanficIDs(mock.Anything, found.ID).Return([]uuid.UUID{draft}, nil)
	m.stories.EXPECT().ListFanficsByIDs(mock.Anything, viewer, []uuid.UUID{draft}).Return([]dto.FanficResponse{}, nil)

	// when
	_, err := svc.Get(context.Background(), found.ID, viewer)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGet_ReportsAMissingSeries(t *testing.T) {
	// given
	svc, m := newTestService(t)
	id := uuid.New()
	m.repo.EXPECT().Get(mock.Anything, id).Return(nil, daoerr.ErrNotFound)

	// when
	_, err := svc.Get(context.Background(), id, uuid.Nil)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}
