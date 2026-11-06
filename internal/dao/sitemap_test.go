package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSitemap_ListsOnlyWhatEveryoneMayRead(t *testing.T) {
	// given a public story, a members-only story and a draft, and a universe with nothing public in it
	w := newStoryWorld(t)
	ctx := context.Background()
	public := w.story(t, "Out in the open", nil)
	w.story(t, "Members only", func(s *spec.NewFanfic) { s.Visibility = "registered" })
	w.story(t, "Not yet", func(s *spec.NewFanfic) { s.Status = "draft" })
	newUniverse(t, w, "Empty Isles")

	// when
	stories, storiesErr := w.repos.Fanfic.ListSitemap(ctx, 10, 0)
	storyCount, storyCountErr := w.repos.Fanfic.CountSitemap(ctx)
	categories, categoriesErr := w.repos.Category.ListSitemap(ctx, 10, 0)
	categoryCount, categoryCountErr := w.repos.Category.CountSitemap(ctx)

	// then
	require.NoError(t, storiesErr)
	require.NoError(t, storyCountErr)
	require.NoError(t, categoriesErr)
	require.NoError(t, categoryCountErr)
	require.Len(t, stories, 1)
	assert.Equal(t, public, stories[0].ID)
	assert.Equal(t, 1, storyCount)
	ids := make([]uuid.UUID, 0, len(categories))
	for _, category := range categories {
		ids = append(ids, category.ID)
	}
	assert.Equal(t, []uuid.UUID{w.category}, ids)
	assert.Equal(t, 1, categoryCount)
}

func TestSitemap_PagesStoriesInTheOrderTheyWereWritten(t *testing.T) {
	// given three public stories written one after another
	w := newStoryWorld(t)
	ctx := context.Background()
	first := w.story(t, "First", nil)
	second := w.story(t, "Second", nil)
	third := w.story(t, "Third", nil)

	// when
	firstFile, firstErr := w.repos.Fanfic.ListSitemap(ctx, 2, 0)
	secondFile, secondErr := w.repos.Fanfic.ListSitemap(ctx, 2, 2)
	pastTheEnd, pastErr := w.repos.Fanfic.ListSitemap(ctx, 2, 4)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	require.NoError(t, pastErr)
	require.Len(t, firstFile, 2)
	assert.Equal(t, []uuid.UUID{first, second}, []uuid.UUID{firstFile[0].ID, firstFile[1].ID})
	require.Len(t, secondFile, 1)
	assert.Equal(t, third, secondFile[0].ID)
	assert.NotNil(t, pastTheEnd)
	assert.Empty(t, pastTheEnd)
}
