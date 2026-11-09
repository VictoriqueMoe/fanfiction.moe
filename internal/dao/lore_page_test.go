package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLorePageDAO_KeepsLorePagesNumberedThroughDeletesAndReorders(t *testing.T) {
	// given three pages
	w := newStoryWorld(t)
	ctx := context.Background()
	universe := newUniverse(t, w, "Lantern Isles")
	var pages []uuid.UUID
	for _, title := range []string{"Tides", "Lamps", "Ships"} {
		id, err := w.repos.LorePage.CreateLorePage(ctx, spec.NewLorePage{CategoryID: universe, Title: title, Body: "<p>.</p>"})
		require.NoError(t, err)
		pages = append(pages, id)
	}

	// when the first goes and the other two swap
	removeErr := w.repos.LorePage.RemoveLorePage(ctx, universe, pages[0])
	reorderErr := w.repos.LorePage.ReorderLore(ctx, spec.LoreOrder{CategoryID: universe, PageIDs: []uuid.UUID{pages[2], pages[1]}})
	listed, listErr := w.repos.LorePage.ListLorePages(ctx, universe)

	// then
	require.NoError(t, removeErr)
	require.NoError(t, reorderErr)
	require.NoError(t, listErr)
	require.Len(t, listed, 2)
	assert.Equal(t, "Ships", listed[0].Title)
	assert.Equal(t, 1, listed[0].Position)
	assert.Equal(t, "Lamps", listed[1].Title)
	assert.Equal(t, 2, listed[1].Position)
}

func TestLorePageDAO_AnEndPageHasNoNeighbourOnThatSide(t *testing.T) {
	// given two pages
	w := newStoryWorld(t)
	ctx := context.Background()
	universe := newUniverse(t, w, "Lantern Isles")
	first, err := w.repos.LorePage.CreateLorePage(ctx, spec.NewLorePage{CategoryID: universe, Title: "Tides", Body: "<p>.</p>"})
	require.NoError(t, err)
	last, err := w.repos.LorePage.CreateLorePage(ctx, spec.NewLorePage{CategoryID: universe, Title: "Lamps", Body: "<p>.</p>"})
	require.NoError(t, err)

	// when
	opening, openingErr := w.repos.LorePage.GetLorePage(ctx, first)
	closing, closingErr := w.repos.LorePage.GetLorePage(ctx, last)

	// then
	require.NoError(t, openingErr)
	require.NoError(t, closingErr)
	assert.Nil(t, opening.Previous)
	require.NotNil(t, opening.Next)
	assert.Equal(t, last, opening.Next.ID)
	assert.Equal(t, "Lamps", opening.Next.Title)
	assert.Equal(t, 2, opening.Next.Position)
	assert.False(t, opening.Next.UpdatedAt.IsZero())
	require.NotNil(t, closing.Previous)
	assert.Equal(t, first, closing.Previous.ID)
	assert.Nil(t, closing.Next)
}
