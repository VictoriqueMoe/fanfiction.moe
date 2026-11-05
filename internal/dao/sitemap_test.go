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
	stories, storiesErr := w.repos.Fanfic.ListSitemap(ctx, 10)
	categories, categoriesErr := w.repos.Category.ListSitemap(ctx, 10)

	// then
	require.NoError(t, storiesErr)
	require.NoError(t, categoriesErr)
	require.Len(t, stories, 1)
	assert.Equal(t, public, stories[0].ID)
	ids := make([]uuid.UUID, 0, len(categories))
	for _, category := range categories {
		ids = append(ids, category.ID)
	}
	assert.Equal(t, []uuid.UUID{w.category}, ids)
}
