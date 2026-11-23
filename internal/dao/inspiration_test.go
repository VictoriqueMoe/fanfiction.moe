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
	links, listErr := w.repos.Inspiration.ListInspired(ctx, spec.InspiredStoryPage{FanficID: second, Reader: aMember, Limit: 20})

	// then
	require.NoError(t, replaceErr)
	require.NoError(t, listErr)
	assert.Equal(t, []uuid.UUID{second}, added)
	require.Len(t, links, 1)
	assert.Equal(t, story, links[0].ID)
}

func TestInspirationRepository_PagesTheStoriesInspiredByOneThatTheReaderMaySee(t *testing.T) {
	// given a source inspiring a public story, a members-only story and a draft
	w := newStoryWorld(t)
	ctx := context.Background()
	source := w.story(t, "Source", nil)
	public := w.story(t, "Public", nil)
	members := w.story(t, "Members", func(s *spec.NewFanfic) { s.Visibility = "registered" })
	draft := w.story(t, "Draft", func(s *spec.NewFanfic) { s.Status = "draft" })
	for _, story := range []uuid.UUID{public, members, draft} {
		_, err := w.repos.Inspiration.Replace(ctx, spec.FanficInspirations{FanficID: story, InspiredByIDs: []uuid.UUID{source}})
		require.NoError(t, err)
	}

	visitor := spec.InspiredStoryPage{FanficID: source, Limit: 20}
	member := spec.InspiredStoryPage{FanficID: source, Reader: spec.Reader{ID: uuid.New()}, Limit: 20}
	author := spec.InspiredStoryPage{FanficID: source, Reader: spec.Reader{ID: w.author}, Limit: 1}

	// when
	visitorTotal, _, visitorErr := w.repos.Inspiration.CountInspired(ctx, visitor)
	memberTotal, _, memberErr := w.repos.Inspiration.CountInspired(ctx, member)
	authorTotal, _, authorErr := w.repos.Inspiration.CountInspired(ctx, author)
	authorPage, pageErr := w.repos.Inspiration.ListInspired(ctx, author)

	// then
	require.NoError(t, visitorErr)
	require.NoError(t, memberErr)
	require.NoError(t, authorErr)
	require.NoError(t, pageErr)
	assert.Equal(t, 1, visitorTotal)
	assert.Equal(t, 2, memberTotal)
	assert.Equal(t, 3, authorTotal, "writers see their own drafts")
	assert.Len(t, authorPage, 1)
}

func TestInspirationRepository_CountsTheInspiredStoriesTheReadersFiltersHide(t *testing.T) {
	// given a source inspiring an English and a Spanish story, and a reader who reads English only
	w := newStoryWorld(t)
	ctx := context.Background()
	source := w.story(t, "Source", nil)
	english := w.story(t, "Lamps", nil)
	spanish := w.story(t, "Faroles", func(s *spec.NewFanfic) { s.Language = "es" })
	for _, story := range []uuid.UUID{english, spanish} {
		_, err := w.repos.Inspiration.Replace(ctx, spec.FanficInspirations{FanficID: story, InspiredByIDs: []uuid.UUID{source}})
		require.NoError(t, err)
	}
	page := spec.InspiredStoryPage{FanficID: source, Reader: spec.Reader{ID: uuid.New(), Languages: []string{"en"}}, Limit: 20}

	// when
	shown, hidden, countErr := w.repos.Inspiration.CountInspired(ctx, page)
	links, listErr := w.repos.Inspiration.ListInspired(ctx, page)

	// then
	require.NoError(t, countErr)
	require.NoError(t, listErr)
	assert.Equal(t, 1, shown)
	assert.Equal(t, 1, hidden)
	require.Len(t, links, 1)
	assert.Equal(t, english, links[0].ID)
}
