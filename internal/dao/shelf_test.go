package dao_test

import (
	"bytes"
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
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
	signedOut, _, signedOutErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author})
	signedIn, _, signedInErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, ViewerID: member, SignedIn: true})
	own, ownTotal, ownErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, ViewerID: w.author, SignedIn: true})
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
	assert.Equal(t, 2, ownTotal)
	require.Len(t, place, 1)
	assert.Equal(t, 1, place[0].Position)
	assert.Equal(t, 1, place[0].PartCount)
}

func TestShelfLists_SearchFindsAnEntryInEveryScript(t *testing.T) {
	// given a reader who bookmarked and follows stories, and a writer with series of the same names
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos).ID
	stories := map[string]uuid.UUID{}
	seriesIDs := map[string]uuid.UUID{}
	titles := []string{"The Lantern Harbour", "Café au Lait", "ひぐらしのなく頃に", "Другая история"}
	for _, title := range titles {
		story := w.story(t, title, nil)
		stories[title] = story
		require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: reader, FanficID: story}))
		require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader, TargetKind: spec.SubscriptionFanfic, TargetID: story}))

		seriesID, err := w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: title})
		require.NoError(t, err)
		seriesIDs[title] = seriesID
	}

	tests := []struct {
		name   string
		search string
		want   string
	}{
		{name: "a whole word", search: "harbour", want: "The Lantern Harbour"},
		{name: "the start of the last word", search: "lantern harb", want: "The Lantern Harbour"},
		{name: "without its accent", search: "cafe", want: "Café au Lait"},
		{name: "Japanese, written without spaces", search: "ひぐらし", want: "ひぐらしのなく頃に"},
		{name: "Cyrillic", search: "истор", want: "Другая история"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			bookmarks, bookmarkTotal, bookmarkErr := w.repos.Bookmark.ListByUser(ctx, spec.BookmarkPage{UserID: reader, ViewerID: reader, IncludePrivate: true, Search: tt.search, Limit: 10})
			series, seriesTotal, seriesErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, ViewerID: w.author, SignedIn: true, Search: tt.search, Limit: 10})
			follows, followErr := w.repos.Subscription.ListFollows(ctx, spec.FollowPage{UserID: reader, Kind: spec.SubscriptionFanfic, Search: tt.search, Limit: 10})

			// then
			require.NoError(t, bookmarkErr)
			require.NoError(t, seriesErr)
			require.NoError(t, followErr)
			assert.Equal(t, 1, bookmarkTotal)
			require.Len(t, bookmarks, 1)
			assert.Equal(t, stories[tt.want], bookmarks[0].FanficID)
			assert.Equal(t, 1, seriesTotal)
			require.Len(t, series, 1)
			assert.Equal(t, seriesIDs[tt.want], series[0].ID)
			require.Len(t, follows, 1)
			assert.Equal(t, stories[tt.want], follows[0].TargetID)
			assert.Equal(t, int32(1), follows[0].Total)
		})
	}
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
	page, total, err := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, ViewerID: w.author, SignedIn: true, Limit: 2, Offset: 1})

	// then
	require.NoError(t, err)
	assert.Len(t, page, 2)
	assert.Equal(t, 3, total)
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

func TestSubscriptionDAO_KeepsOnePairingPerPairOfCharacters(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	pair := spec.Pairing{FirstCharacterID: w.victorique, SecondCharacterID: w.kazuya}
	if bytes.Compare(w.victorique[:], w.kazuya[:]) > 0 {
		pair = spec.Pairing{FirstCharacterID: w.kazuya, SecondCharacterID: w.victorique}
	}

	// when
	first, err := w.repos.Character.FindOrCreatePairing(ctx, pair)
	require.NoError(t, err)
	second, err := w.repos.Character.FindOrCreatePairing(ctx, pair)
	require.NoError(t, err)
	found, err := w.repos.Character.ListPairingsFor(ctx, []spec.Pairing{pair})

	// then
	require.NoError(t, err)
	assert.Equal(t, first, second)
	require.Len(t, found, 1)
	assert.Equal(t, first, found[0].ID)
	assert.ElementsMatch(t, []string{"Victorique de Blois", "Kazuya Kujou"}, []string{found[0].FirstName, found[0].SecondName})
}

func TestWranglingDAO_MergingACharacterMovesItsFollowersAndPairings(t *testing.T) {
	// given a duplicate Victorique, followed on her own and in two pairings
	w := newStoryWorld(t)
	ctx := context.Background()
	duplicate := daotest.CreateCharacter(t, w.repos, w.category, w.author, "Victorique")
	ordered := func(a, b uuid.UUID) spec.Pairing {
		if bytes.Compare(a[:], b[:]) > 0 {
			a, b = b, a
		}

		return spec.Pairing{FirstCharacterID: a, SecondCharacterID: b}
	}
	withKazuya, err := w.repos.Character.FindOrCreatePairing(ctx, ordered(duplicate, w.kazuya))
	require.NoError(t, err)
	withHerself, err := w.repos.Character.FindOrCreatePairing(ctx, ordered(duplicate, w.victorique))
	require.NoError(t, err)
	fan, shipper, oddity := daotest.CreateUser(t, w.repos).ID, daotest.CreateUser(t, w.repos).ID, daotest.CreateUser(t, w.repos).ID
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: fan, TargetKind: spec.SubscriptionCharacter, TargetID: duplicate}))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: shipper, TargetKind: spec.SubscriptionPairing, TargetID: withKazuya}))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: oddity, TargetKind: spec.SubscriptionPairing, TargetID: withHerself}))

	// when
	err = w.repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: duplicate, TargetID: w.victorique})

	// then the fan follows the real Victorique, the shipper follows her pairing with Kazuya, and a pairing with herself is gone
	require.NoError(t, err)
	victoriqueFans, _ := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriptionTarget{TargetKind: spec.SubscriptionCharacter, TargetID: w.victorique})
	assert.Equal(t, []uuid.UUID{fan}, victoriqueFans)
	moved, err := w.repos.Character.ListPairingsFor(ctx, []spec.Pairing{ordered(w.victorique, w.kazuya)})
	require.NoError(t, err)
	require.Len(t, moved, 1)
	shippers, _ := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriptionTarget{TargetKind: spec.SubscriptionPairing, TargetID: moved[0].ID})
	assert.Equal(t, []uuid.UUID{shipper}, shippers)
	odditySubs, _ := w.repos.Subscription.ListByUser(ctx, oddity)
	assert.Empty(t, odditySubs)
}

func TestSubscriptionDAO_ListsOneKindOfFollowWithItsTitleAndHidesOthersDrafts(t *testing.T) {
	// given the reader follows a published story, a story that went back to draft, and a character
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos).ID
	published := w.story(t, "The Grey Wolf", nil)
	draft := w.story(t, "Not ready", func(s *spec.NewFanfic) { s.Status = "draft" })
	for _, ref := range []spec.SubscriptionRef{
		{UserID: reader, TargetKind: spec.SubscriptionFanfic, TargetID: published},
		{UserID: reader, TargetKind: spec.SubscriptionFanfic, TargetID: draft},
		{UserID: reader, TargetKind: spec.SubscriptionCharacter, TargetID: w.victorique},
	} {
		require.NoError(t, w.repos.Subscription.Subscribe(ctx, ref))
	}

	// when
	stories, err := w.repos.Subscription.ListFollows(ctx, spec.FollowPage{UserID: reader, Kind: spec.SubscriptionFanfic, Limit: 20})
	require.NoError(t, err)
	counts, countErr := w.repos.Subscription.CountFollows(ctx, reader)

	// then
	require.NoError(t, countErr)
	require.Len(t, stories, 1)
	assert.Equal(t, "The Grey Wolf", stories[0].Title)
	assert.Equal(t, map[string]int{"fanfic": 1, "character": 1}, counts)
}

func TestCharacterDAO_ListsACharactersPairingsAcrossPublishedStories(t *testing.T) {
	// given Victorique is paired with Kazuya twice and with Avril once, plus a draft pairing her with Grevil
	w := newStoryWorld(t)
	ctx := context.Background()
	group := 0
	paired := func(partner uuid.UUID) func(*spec.NewFanfic) {
		return func(s *spec.NewFanfic) {
			s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.victorique, PairingGroup: &group}, {CharacterID: partner, PairingGroup: &group}}
		}
	}
	w.story(t, "One", paired(w.kazuya))
	w.story(t, "Two", paired(w.kazuya))
	w.story(t, "Three", paired(w.avril))
	w.story(t, "Draft", func(s *spec.NewFanfic) {
		paired(w.grevil)(s)
		s.Status = "draft"
	})

	// when
	got, err := w.repos.Character.ListPairings(ctx, spec.CharacterPairingPage{CharacterID: w.victorique, Limit: 20})
	require.NoError(t, err)
	total, countErr := w.repos.Character.CountPairings(ctx, spec.CharacterPairingPage{CharacterID: w.victorique})

	// then
	require.NoError(t, countErr)
	assert.Equal(t, []model.CharacterPairingRow{
		{PartnerID: w.kazuya, PartnerName: "Kazuya Kujou", StoryCount: 2},
		{PartnerID: w.avril, PartnerName: "Avril Bradley", StoryCount: 1},
	}, got)
	assert.Equal(t, 2, total)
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
