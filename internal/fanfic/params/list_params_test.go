package params

import (
	"testing"
	"time"

	"fanfiction.moe/internal/bounds"

	"github.com/stretchr/testify/assert"
)

func TestNewListParams_FallsBackToSafeDefaults(t *testing.T) {
	// when
	got := NewListParams(ListParams{Sort: "kudos", Rating: "everything"}, bounds.NewPage(0, 0))

	// then mature and explicit stories stay out unless the reader asks for them
	assert.Equal(t, SortUpdated, got.Sort)
	assert.Equal(t, []string{"general", "teen"}, got.Ratings())
	assert.Equal(t, bounds.DefaultLimit, got.Limit)
}

func TestNewListParams_RelevanceNeedsAQuery(t *testing.T) {
	// when
	withoutQuery := NewListParams(ListParams{Sort: SortRelevance}, bounds.NewPage(0, 0))
	withQuery := NewListParams(ListParams{Sort: SortRelevance, Query: "library"}, bounds.NewPage(0, 0))

	// then
	assert.Equal(t, SortUpdated, withoutQuery.Sort)
	assert.Equal(t, SortRelevance, withQuery.Sort)
}

func TestListParams_WordRange(t *testing.T) {
	tests := []struct {
		length  string
		wantMin int
		wantMax int
	}{
		{length: "", wantMin: 0, wantMax: 0},
		{length: "under-1k", wantMin: 0, wantMax: 1000},
		{length: "over-10k", wantMin: 10001, wantMax: 0},
	}

	for _, tt := range tests {
		t.Run(tt.length, func(t *testing.T) {
			// when
			gotMin, gotMax := ListParams{Length: tt.length}.WordRange()

			// then
			assert.Equal(t, tt.wantMin, gotMin)
			assert.Equal(t, tt.wantMax, gotMax)
		})
	}
}

func TestListParams_UpdatedSinceAndStatus(t *testing.T) {
	// given
	now := time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)

	// when
	week := ListParams{Time: "week"}.UpdatedSince(now)
	anyTime := ListParams{Time: "all"}.UpdatedSince(now)

	// then
	assert.Equal(t, now.Add(-7*24*time.Hour), *week)
	assert.Nil(t, anyTime)
	assert.Equal(t, "in_progress", ListParams{Status: "in-progress"}.StatusFilter())
	assert.Equal(t, "complete", ListParams{Status: "complete"}.StatusFilter())
	assert.Equal(t, "", ListParams{Status: "draft"}.StatusFilter())
}
