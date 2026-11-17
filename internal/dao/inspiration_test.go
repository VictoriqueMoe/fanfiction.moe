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
	links, listErr := w.repos.Inspiration.ListInspired(ctx, spec.InspiredStoryPage{FanficID: second, SignedIn: true, Limit: 20})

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
	member := spec.InspiredStoryPage{FanficID: source, ViewerID: uuid.New(), SignedIn: true, Limit: 20}
	author := spec.InspiredStoryPage{FanficID: source, ViewerID: w.author, SignedIn: true, Limit: 1}

	// when
	visitorTotal, visitorErr := w.repos.Inspiration.CountInspired(ctx, visitor)
	memberTotal, memberErr := w.repos.Inspiration.CountInspired(ctx, member)
	authorTotal, authorErr := w.repos.Inspiration.CountInspired(ctx, author)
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
