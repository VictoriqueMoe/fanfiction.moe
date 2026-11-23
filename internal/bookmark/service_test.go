package bookmark

import (
	"context"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo    *repository.MockBookmarkRepository
		fanfics *repository.MockFanficRepository
		block   *block.MockService
		stories *fanfic.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:    repository.NewMockBookmarkRepository(t),
		fanfics: repository.NewMockFanficRepository(t),
		block:   block.NewMockService(t),
		stories: fanfic.NewMockService(t),
	}

	return NewService(m.repo, m.fanfics, m.block, m.stories, contentfilter.New(slursrule.New())).(*service), m
}

func TestSave_MakesARecommendationPublic(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, Status: "complete"}}
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, story.Author.ID).Return(false, nil)
	m.repo.EXPECT().Upsert(mock.Anything, spec.BookmarkUpsert{
		UserID:    reader,
		FanficID:  story.ID,
		Notes:     "Read this one.",
		IsPrivate: false,
		IsRec:     true,
	}).Return(nil)

	// when
	err := svc.Save(context.Background(), reader, story.ID, dto.BookmarkRequest{Notes: "  Read this one.  ", IsPrivate: true, IsRec: true})

	// then
	require.NoError(t, err)
}

func TestSave_RefusesNotesOverTheLimit(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	err := svc.Save(context.Background(), uuid.New(), uuid.New(), dto.BookmarkRequest{Notes: strings.Repeat("a", maxNoteRunes+1)})

	// then
	assert.ErrorIs(t, err, ErrNotesTooLong)
}

func TestSave_TreatsSomeoneElsesDraftAsMissing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	story := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Author: model.UserSummary{ID: uuid.New()}, Status: model.FanficStatusDraft}}
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	err := svc.Save(context.Background(), uuid.New(), story.ID, dto.BookmarkRequest{})

	// then
	assert.ErrorIs(t, err, ErrStoryMissing)
}

func TestRemove_ReportsAMissingBookmark(t *testing.T) {
	// given
	svc, m := newTestService(t)
	ref := spec.FanficUserRef{UserID: uuid.New(), FanficID: uuid.New()}
	m.repo.EXPECT().Delete(mock.Anything, ref).Return(false, nil)

	// when
	err := svc.Remove(context.Background(), ref.UserID, ref.FanficID)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestList_ShowsOnlyPublicBookmarksToOthersAndKeepsTheirOrder(t *testing.T) {
	// given a reader who hides Mature stories, reads only German and blocked one author
	svc, m := newTestService(t)
	owner := uuid.New()
	viewer := spec.Reader{ID: uuid.New(), HidesMature: true, Languages: []string{"de"}}
	anyLanguage := spec.Reader{ID: viewer.ID, HidesMature: true}
	blocked := []uuid.UUID{uuid.New()}
	newer, older, hidden := uuid.New(), uuid.New(), uuid.New()
	saved := time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)
	m.block.EXPECT().GetBlockedIDs(mock.Anything, viewer.ID).Return(blocked, nil)
	m.repo.EXPECT().ListByUser(mock.Anything, spec.BookmarkPage{UserID: owner, Reader: anyLanguage, ExcludeUserIDs: blocked, IncludePrivate: false, Limit: 20, Offset: 0}).
		Return([]model.Bookmark{
			{FanficID: newer, IsRec: true, CreatedAt: saved, UpdatedAt: saved},
			{FanficID: hidden, CreatedAt: saved, UpdatedAt: saved},
			{FanficID: older, CreatedAt: saved, UpdatedAt: saved},
		}, 3, 1, nil)
	m.stories.EXPECT().ListFanficsByIDs(mock.Anything, anyLanguage, []uuid.UUID{newer, hidden, older}).
		Return([]dto.FanficResponse{{ID: newer, Title: "Newer"}, {ID: older, Title: "Older"}}, nil)

	// when
	got, err := svc.List(context.Background(), owner, viewer, "", bounds.NewPage(20, 0))

	// then the story the viewer may not see is left out, and bookmarks ignore the reader's languages
	require.NoError(t, err)
	require.Len(t, got.Bookmarks, 2)
	assert.Equal(t, "Newer", got.Bookmarks[0].Fanfic.Title)
	assert.True(t, got.Bookmarks[0].Bookmark.IsRec)
	assert.Equal(t, "Older", got.Bookmarks[1].Fanfic.Title)
	assert.Equal(t, 3, got.Total)
	assert.Equal(t, 1, got.HiddenCount)
}
