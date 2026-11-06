package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKudosDAO_CountsEachReaderOnceAndForgetsRemovedKudos(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Kudosed", nil)
	reader := daotest.CreateUser(t, w.repos).ID
	ref := spec.FanficUserRef{UserID: reader, FanficID: story}

	// when the same reader leaves kudos twice, then takes them back
	first, firstErr := w.repos.Kudos.Add(ctx, ref)
	second, secondErr := w.repos.Kudos.Add(ctx, ref)
	afterAdding, _ := w.repos.Fanfic.GetByID(ctx, story)
	removed, removeErr := w.repos.Kudos.Remove(ctx, ref)
	afterRemoving, _ := w.repos.Fanfic.GetByID(ctx, story)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	require.NoError(t, removeErr)
	assert.True(t, first)
	assert.False(t, second)
	assert.True(t, removed)
	assert.Equal(t, 1, afterAdding.KudosCount)
	assert.Equal(t, 0, afterRemoving.KudosCount)
}

func TestKudosDAO_ForgetsTheKudosOfADeletedReader(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Kudosed", nil)
	reader := daotest.CreateUser(t, w.repos).ID
	_, err := w.repos.Kudos.Add(ctx, spec.FanficUserRef{UserID: reader, FanficID: story})
	require.NoError(t, err)

	// when
	_, err = w.repos.DB().ExecContext(ctx, "DELETE FROM users WHERE id = $1", reader)
	require.NoError(t, err)
	after, getErr := w.repos.Fanfic.GetByID(ctx, story)

	// then
	require.NoError(t, getErr)
	assert.Equal(t, 0, after.KudosCount)
}

func TestBookmarkDAO_ShowsPrivateBookmarksOnlyToTheirOwner(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	shown := w.story(t, "Shown", nil)
	kept := w.story(t, "Kept", nil)
	reader := daotest.CreateUser(t, w.repos).ID
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: reader, FanficID: shown, IsRec: true}))
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: reader, FanficID: kept, Notes: "mine", IsPrivate: true}))

	// when
	own, ownTotal, ownErr := w.repos.Bookmark.ListByUser(ctx, spec.BookmarkPage{UserID: reader, ViewerID: reader, IncludePrivate: true, Limit: 10})
	public, publicTotal, publicErr := w.repos.Bookmark.ListByUser(ctx, spec.BookmarkPage{UserID: reader, ViewerID: uuid.Nil, Limit: 10})
	story, _ := w.repos.Fanfic.GetByID(ctx, kept)

	// then
	require.NoError(t, ownErr)
	require.NoError(t, publicErr)
	assert.Equal(t, 2, ownTotal)
	assert.Len(t, own, 2)
	assert.Equal(t, 1, publicTotal)
	require.Len(t, public, 1)
	assert.Equal(t, shown, public[0].FanficID)
	assert.Equal(t, 1, story.BookmarkCount)
}

func TestBookmarkDAO_UpdatesTheNotesInPlace(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Noted", nil)
	ref := spec.FanficUserRef{UserID: w.author, FanficID: story}
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: w.author, FanficID: story, Notes: "first", IsPrivate: true}))

	// when
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: w.author, FanficID: story, Notes: "second", IsPrivate: true}))
	got, err := w.repos.Bookmark.Get(ctx, ref)
	after, _ := w.repos.Fanfic.GetByID(ctx, story)

	// then
	require.NoError(t, err)
	assert.Equal(t, "second", got.Notes)
	assert.Equal(t, 1, after.BookmarkCount)
}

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
	ids, listErr := w.repos.Series.ListFanficIDs(ctx, seriesID)
	places, placesErr := w.repos.Series.ListPlaces(ctx, spec.SeriesPlacesLookup{FanficID: first, ViewerID: uuid.Nil})

	// then
	require.NoError(t, removeErr)
	require.NoError(t, reorderErr)
	require.NoError(t, listErr)
	require.NoError(t, placesErr)
	assert.True(t, removed)
	assert.Equal(t, []uuid.UUID{third, first}, ids)
	require.Len(t, places, 1)
	assert.Equal(t, 2, places[0].Position)
	assert.Equal(t, 2, places[0].PartCount)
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
	signedOut, signedOutErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author})
	signedIn, signedInErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, ViewerID: member, SignedIn: true})
	own, ownErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, ViewerID: w.author, SignedIn: true})
	place, placeErr := w.repos.Series.ListPlaces(ctx, spec.SeriesPlacesLookup{FanficID: public})

	// then drafts never count for others, members-only parts only for members, and an all-draft series shows only to its owner
	require.NoError(t, signedOutErr)
	require.NoError(t, signedInErr)
	require.NoError(t, ownErr)
	require.NoError(t, placeErr)
	require.Len(t, signedOut, 1)
	assert.Equal(t, 1, signedOut[0].StoryCount)
	require.Len(t, signedIn, 1)
	assert.Equal(t, 2, signedIn[0].StoryCount)
	assert.Len(t, own, 2)
	require.Len(t, place, 1)
	assert.Equal(t, 1, place[0].Position)
	assert.Equal(t, 1, place[0].PartCount)
}

func TestFanficDAO_FindsTheStoryAnUploadBelongsTo(t *testing.T) {
	// given a story with a cover and thumbnail
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Covered", nil)
	require.NoError(t, w.repos.Fanfic.UpdateCoverImage(ctx, spec.FanficCoverUpdate{ID: story, ImageURL: "/uploads/fanfics/cover.webp", ThumbnailURL: "/uploads/fanfics/cover-thumb.webp"}))

	// when
	byCover, coverErr := w.repos.Fanfic.GetUploadFanficID(ctx, "/uploads/fanfics/cover.webp")
	byThumbnail, thumbnailErr := w.repos.Fanfic.GetUploadFanficID(ctx, "/uploads/fanfics/cover-thumb.webp")
	_, missingErr := w.repos.Fanfic.GetUploadFanficID(ctx, "/uploads/fanfics/nobody.webp")

	// then
	require.NoError(t, coverErr)
	require.NoError(t, thumbnailErr)
	assert.Equal(t, story, byCover)
	assert.Equal(t, story, byThumbnail)
	assert.ErrorIs(t, missingErr, daoerr.ErrNotFound)
}

func TestSubscriptionDAO_ForgetsSubscriptionsToADeletedStory(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Followed", nil)
	reader := daotest.CreateUser(t, w.repos).ID
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story}
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader, TargetKind: target.TargetKind, TargetID: story}))
	before, err := w.repos.Subscription.ListSubscriberIDs(ctx, target)
	require.NoError(t, err)

	// when
	_, err = w.repos.DB().ExecContext(ctx, "DELETE FROM fanfics WHERE id = $1", story)
	require.NoError(t, err)
	after, listErr := w.repos.Subscription.ListSubscriberIDs(ctx, target)

	// then
	require.NoError(t, listErr)
	assert.Equal(t, []uuid.UUID{reader}, before)
	assert.Empty(t, after)
}

func TestBlockRepository_EndsSubscriptionsBothWays(t *testing.T) {
	// given each follows the other, and the reader follows the author's story
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Followed", nil)
	reader := daotest.CreateUser(t, w.repos).ID
	bystander := daotest.CreateUser(t, w.repos).ID
	subscribe := func(user uuid.UUID, kind spec.SubscriptionKind, target uuid.UUID) {
		require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: user, TargetKind: kind, TargetID: target}))
	}
	subscribe(reader, spec.SubscriptionUser, w.author)
	subscribe(reader, spec.SubscriptionFanfic, story)
	subscribe(w.author, spec.SubscriptionUser, reader)
	subscribe(bystander, spec.SubscriptionFanfic, story)

	// when the author blocks the reader
	err := w.repos.Block.Block(ctx, spec.BlockSpec{BlockerID: w.author, BlockedID: reader})

	// then only the bystander still follows the story
	require.NoError(t, err)
	readerSubs, _ := w.repos.Subscription.ListByUser(ctx, reader)
	authorSubs, _ := w.repos.Subscription.ListByUser(ctx, w.author)
	storySubs, _ := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story})
	assert.Empty(t, readerSubs)
	assert.Empty(t, authorSubs)
	assert.Equal(t, []uuid.UUID{bystander}, storySubs)
}
