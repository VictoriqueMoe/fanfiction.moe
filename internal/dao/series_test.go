package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSeriesDAO_KeepsPartsNumberedThroughRemovalsAndReorders(t *testing.T) {
	// given a series of three
	w := newStoryWorld(t)
	ctx := context.Background()
	first, second, third := w.story(t, "One", nil), w.story(t, "Two", nil), w.story(t, "Three", nil)
	seriesID, err := w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: "Lanterns"})
	require.NoError(t, err)
	for _, story := range []uuid.UUID{first, second, third} {
		added, err := w.repos.Series.AddFanfic(ctx, spec.SeriesFanficRef{SeriesID: seriesID, FanficID: story})
		require.NoError(t, err)
		require.True(t, added)
	}

	// when the middle part goes and the rest swap places
	removed, removeErr := w.repos.Series.RemoveFanfic(ctx, spec.SeriesFanficRef{SeriesID: seriesID, FanficID: second})
	reorderErr := w.repos.Series.Reorder(ctx, spec.SeriesOrder{SeriesID: seriesID, FanficIDs: []uuid.UUID{third, first}})
	found, getErr := w.repos.Series.Get(ctx, seriesID)
	memberships, membershipsErr := w.repos.Series.ListForFanfic(ctx, spec.FanficSeriesLookup{FanficID: first, ViewerID: uuid.Nil})

	// then
	require.NoError(t, removeErr)
	require.NoError(t, reorderErr)
	require.NoError(t, getErr)
	require.NoError(t, membershipsErr)
	assert.True(t, removed)
	assert.Equal(t, []uuid.UUID{third, first}, found.FanficIDs)
	require.Len(t, memberships, 1)
	assert.Equal(t, 2, memberships[0].Position)
	assert.Equal(t, 2, memberships[0].PartCount)
}

func TestSeriesDAO_CountsOnlyThePartsTheViewerCanSee(t *testing.T) {
	// given one series with a public part, a members-only part and a draft, and another holding only a draft
	w := newStoryWorld(t)
	ctx := context.Background()
	public := w.story(t, "Public", nil)
	members := w.story(t, "Members", func(s *spec.NewFanfic) { s.Visibility = "registered" })
	draft := w.story(t, "Draft", func(s *spec.NewFanfic) { s.Status = "draft" })
	hidden := w.story(t, "Hidden", func(s *spec.NewFanfic) { s.Status = "draft" })
	mixed, err := w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: "Mixed"})
	require.NoError(t, err)
	unseen, err := w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: "Unseen"})
	require.NoError(t, err)
	for _, part := range []spec.SeriesFanficRef{{SeriesID: mixed, FanficID: draft}, {SeriesID: mixed, FanficID: members}, {SeriesID: mixed, FanficID: public}, {SeriesID: unseen, FanficID: hidden}} {
		_, err := w.repos.Series.AddFanfic(ctx, part)
		require.NoError(t, err)
	}
	member := daotest.CreateUser(t, w.repos).ID

	// when
	signedOut, _, signedOutErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author})
	signedIn, _, signedInErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, Reader: spec.Reader{ID: member}})
	own, ownTotal, ownErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, Reader: spec.Reader{ID: w.author}})
	membership, membershipErr := w.repos.Series.ListForFanfic(ctx, spec.FanficSeriesLookup{FanficID: public})

	// then drafts never count for others, members-only parts only for members, and an all-draft series shows only to its owner
	require.NoError(t, signedOutErr)
	require.NoError(t, signedInErr)
	require.NoError(t, ownErr)
	require.NoError(t, membershipErr)
	require.Len(t, signedOut, 1)
	assert.Equal(t, 1, signedOut[0].StoryCount)
	require.Len(t, signedIn, 1)
	assert.Equal(t, 2, signedIn[0].StoryCount)
	assert.Len(t, own, 2)
	assert.Equal(t, 2, ownTotal)
	require.Len(t, membership, 1)
	assert.Equal(t, 1, membership[0].Position)
	assert.Equal(t, 1, membership[0].PartCount)
}

func TestSeriesDAO_LeavesUnlistedPartsOutForEveryoneButTheOwner(t *testing.T) {
	// given a series with a public part followed by an unlisted one
	w := newStoryWorld(t)
	ctx := context.Background()
	public := w.story(t, "Public", nil)
	link := w.story(t, "Link only", func(s *spec.NewFanfic) { s.Visibility = "unlisted" })
	series, err := w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: "Lamps"})
	require.NoError(t, err)
	for _, part := range []uuid.UUID{public, link} {
		_, err := w.repos.Series.AddFanfic(ctx, spec.SeriesFanficRef{SeriesID: series, FanficID: part})
		require.NoError(t, err)
	}
	member := spec.Reader{ID: daotest.CreateUser(t, w.repos).ID}

	// when
	found, foundErr := w.repos.Series.Get(ctx, series)
	listed, _, listedErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, Reader: member})
	onPublic, onPublicErr := w.repos.Series.ListForFanfic(ctx, spec.FanficSeriesLookup{FanficID: public, ViewerID: member.ID})
	onLink, onLinkErr := w.repos.Series.ListForFanfic(ctx, spec.FanficSeriesLookup{FanficID: link, ViewerID: member.ID})

	// then a reader who has the link sees where the part sits, while nothing else counts it
	require.NoError(t, foundErr)
	require.NoError(t, listedErr)
	require.NoError(t, onPublicErr)
	require.NoError(t, onLinkErr)
	assert.Equal(t, []uuid.UUID{link}, found.UnlistedIDs)
	require.Len(t, listed, 1)
	assert.Equal(t, 1, listed[0].StoryCount)
	require.Len(t, onPublic, 1)
	assert.Equal(t, 1, onPublic[0].PartCount)
	require.Len(t, onLink, 1)
	assert.Equal(t, 2, onLink[0].Position)
	assert.Equal(t, 2, onLink[0].PartCount)
}

func TestSeriesDAO_CountsThePartsTheReadersFiltersHide(t *testing.T) {
	// given a series with an English and a Spanish part, and a reader who reads English only
	w := newStoryWorld(t)
	ctx := context.Background()
	english := w.story(t, "Lamps", nil)
	spanish := w.story(t, "Faroles", func(s *spec.NewFanfic) { s.Language = "es" })
	series, err := w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: "Harbour"})
	require.NoError(t, err)
	for _, part := range []uuid.UUID{english, spanish} {
		_, err := w.repos.Series.AddFanfic(ctx, spec.SeriesFanficRef{SeriesID: series, FanficID: part})
		require.NoError(t, err)
	}
	reader := spec.Reader{ID: daotest.CreateUser(t, w.repos).ID, Languages: []string{"en"}}

	// when
	listed, _, err := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, Reader: reader})

	// then
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, 1, listed[0].StoryCount)
	assert.Equal(t, 1, listed[0].HiddenCount)
}

func TestSeriesDAO_PagesTheListAndStillCountsEverySeries(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	for _, title := range []string{"First", "Second", "Third"} {
		_, err := w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: title})
		require.NoError(t, err)
	}

	// when
	page, total, err := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, Reader: spec.Reader{ID: w.author}, Limit: 2, Offset: 1})

	// then
	require.NoError(t, err)
	assert.Len(t, page, 2)
	assert.Equal(t, 3, total)
}

func TestSeriesDAO_KeepsAndClearsTheCover(t *testing.T) {
	// given a series
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	owner := daotest.CreateUser(t, repos)
	id, err := repos.Series.Create(ctx, spec.NewSeries{UserID: owner.ID, Title: "Lamps"})
	require.NoError(t, err)

	// when a cover is set
	require.NoError(t, repos.Series.UpdateCover(ctx, spec.SeriesCoverUpdate{ID: id, ImageURL: "/uploads/series/lamps.webp"}))
	got, getErr := repos.Series.Get(ctx, id)
	listed, _, listErr := repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: owner.ID, Reader: spec.Reader{ID: owner.ID}, Limit: 10})

	// then the series and its listing carry it
	require.NoError(t, getErr)
	require.NoError(t, listErr)
	assert.Equal(t, "/uploads/series/lamps.webp", got.Cover.URL)
	require.Len(t, listed, 1)
	assert.Equal(t, "/uploads/series/lamps.webp", listed[0].Cover.URL)

	// when it is taken off
	require.NoError(t, repos.Series.UpdateCover(ctx, spec.SeriesCoverUpdate{ID: id}))
	cleared, err := repos.Series.Get(ctx, id)

	// then
	require.NoError(t, err)
	assert.Empty(t, cleared.Cover.URL)
}

func TestSeriesDAO_KeepsTheCoverCaptionTheWriterGave(t *testing.T) {
	// given a series whose cover caption credits the artist
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	owner := daotest.CreateUser(t, repos)
	id, err := repos.Series.Create(ctx, spec.NewSeries{UserID: owner.ID, Title: "Lamps", CoverCaption: "Art by Avril"})
	require.NoError(t, err)
	created, err := repos.Series.Get(ctx, id)
	require.NoError(t, err)

	// when the writer changes it
	updateErr := repos.Series.Update(ctx, spec.SeriesUpdate{ID: id, Title: "Lamps", CoverCaption: "https://example.com/grevil"})
	got, getErr := repos.Series.Get(ctx, id)

	// then
	require.NoError(t, updateErr)
	require.NoError(t, getErr)
	assert.Equal(t, "Art by Avril", created.CoverCaption)
	assert.Equal(t, "https://example.com/grevil", got.CoverCaption)
}
