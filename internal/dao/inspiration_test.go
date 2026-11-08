package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInspirationRepository_ReportsOnlyNewlyAddedLinks(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story, first, second := w.story(t, "Sequel", nil), w.story(t, "First", nil), w.story(t, "Second", nil)
	_, err := w.repos.Inspiration.Replace(ctx, spec.FanficInspirations{FanficID: story, InspiredByIDs: []uuid.UUID{first}})
	require.NoError(t, err)

	// when the author swaps the first for the second
	added, replaceErr := w.repos.Inspiration.Replace(ctx, spec.FanficInspirations{FanficID: story, InspiredByIDs: []uuid.UUID{second}})
	links, listErr := w.repos.Inspiration.ListLinks(ctx, second)

	// then
	require.NoError(t, replaceErr)
	require.NoError(t, listErr)
	assert.Equal(t, []uuid.UUID{second}, added)
	require.Len(t, links, 1)
	assert.Equal(t, story, links[0].ID)
	assert.Equal(t, "to", links[0].Direction)
}
