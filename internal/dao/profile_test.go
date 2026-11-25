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

func TestUserDAO_GetProfileByUsername_CountsWhatTheViewerMaySee(t *testing.T) {
	// given a writer with a public story, a members-only story and a draft
	w := newStoryWorld(t)
	ctx := context.Background()
	writer, err := w.repos.User.GetByID(ctx, w.author)
	require.NoError(t, err)
	reader := daotest.CreateUser(t, w.repos)
	public := w.story(t, "Out in the open", nil)
	members := w.story(t, "Members only", func(s *spec.NewFanfic) { s.Visibility = "registered" })
	w.story(t, "Not yet", func(s *spec.NewFanfic) {
		s.Status = "draft"
	})
	_, err = w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: "Lamps"})
	require.NoError(t, err)
	newUniverse(t, w, "Lantern Isles")
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: w.author, FanficID: public}))
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: w.author, FanficID: members, IsPrivate: true}))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader.ID, TargetKind: spec.SubscriptionUser, TargetID: w.author}))

	// when
	anonymous, anonErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username})
	member, memberErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, Reader: spec.Reader{ID: reader.ID}})
	self, selfErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, Reader: spec.Reader{ID: w.author}})
	missing, missingErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: "nobody-here"})

	// then
	require.NoError(t, anonErr)
	require.NoError(t, memberErr)
	require.NoError(t, selfErr)
	require.NoError(t, missingErr)
	assert.Nil(t, missing)
	assert.Equal(t, writer.Username, anonymous.Username)
	assert.Equal(t, 1, anonymous.Stats.StoryCount)
	assert.Equal(t, 1, anonymous.Stats.BookmarkCount)
	assert.Equal(t, 2, member.Stats.StoryCount)
	assert.Equal(t, 1, member.Stats.BookmarkCount, "a private bookmark is the writer's alone")
	assert.Equal(t, 3, self.Stats.StoryCount, "writers see their own drafts")
	assert.Equal(t, 2, self.Stats.BookmarkCount)
	assert.Equal(t, 1, self.Stats.SeriesCount)
	assert.Equal(t, 1, self.Stats.UniverseCount)
	assert.Equal(t, 1, self.Stats.FollowerCount)
}

func TestUserDAO_AProfileLeavesOutUnlistedAndAnonymousStoriesForOthers(t *testing.T) {
	// given a writer with a signed story, an unlisted one and an anonymous one, and a reader who bookmarked the unlisted one
	w := newStoryWorld(t)
	ctx := context.Background()
	writer, err := w.repos.User.GetByID(ctx, w.author)
	require.NoError(t, err)
	reader := daotest.CreateUser(t, w.repos)
	w.story(t, "Signed", nil)
	link := w.story(t, "Link only", func(s *spec.NewFanfic) { s.Visibility = "unlisted" })
	w.story(t, "Unsigned", func(s *spec.NewFanfic) { s.Anonymous = true })
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: reader.ID, FanficID: link}))
	readerProfile, err := w.repos.User.GetByID(ctx, reader.ID)
	require.NoError(t, err)

	// when
	seenByReader, err := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, Reader: spec.Reader{ID: reader.ID}})
	require.NoError(t, err)
	seenByWriter, err := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, Reader: spec.Reader{ID: w.author}})
	require.NoError(t, err)
	bookmarksSeenByOthers, err := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: readerProfile.Username, Reader: spec.Reader{ID: uuid.New()}})
	require.NoError(t, err)
	bookmarksSeenByThemselves, err := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: readerProfile.Username, Reader: spec.Reader{ID: reader.ID}})
	require.NoError(t, err)

	// then
	assert.Equal(t, 1, seenByReader.Stats.StoryCount)
	assert.Equal(t, 3, seenByWriter.Stats.StoryCount)
	assert.Zero(t, bookmarksSeenByOthers.Stats.BookmarkCount, "a bookmark would give the unlisted story's link away")
	assert.Equal(t, 1, bookmarksSeenByThemselves.Stats.BookmarkCount)
}

func TestUserDAO_AProfileCountsOnlyTheStoriesItsListShowsTheReader(t *testing.T) {
	// given a writer with an English, a Spanish and a Mature story
	w := newStoryWorld(t)
	ctx := context.Background()
	writer, err := w.repos.User.GetByID(ctx, w.author)
	require.NoError(t, err)
	w.story(t, "Lamps", nil)
	w.story(t, "Faroles", func(s *spec.NewFanfic) { s.Language = "es" })
	w.story(t, "Tower", func(s *spec.NewFanfic) { s.Rating = "mature" })
	englishHider := spec.Reader{ID: daotest.CreateUser(t, w.repos).ID, HidesMature: true, Languages: []string{"en"}}
	blocker := daotest.CreateUser(t, w.repos).ID

	// when
	filtered, filteredErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, Reader: englishHider})
	blocked, blockedErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, Reader: spec.Reader{ID: blocker}, ExcludeUserIDs: []uuid.UUID{w.author}})
	w.exec(t, `UPDATE users SET banned_at = NOW() WHERE id = $1`, w.author)
	banned, bannedErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, Reader: spec.Reader{ID: blocker}})
	own, ownErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, Reader: spec.Reader{ID: w.author}})

	// then
	require.NoError(t, filteredErr)
	require.NoError(t, blockedErr)
	require.NoError(t, bannedErr)
	require.NoError(t, ownErr)
	assert.Equal(t, 1, filtered.Stats.StoryCount, "only the English story the reader can see")
	assert.Zero(t, blocked.Stats.StoryCount, "nothing from someone the reader blocked")
	assert.Zero(t, banned.Stats.StoryCount, "nothing from a banned writer")
	assert.Equal(t, 3, own.Stats.StoryCount, "a banned writer still sees their own")
}

func TestUserDAO_TheProfilesReaderCountFollowsFollowsUnfollowsAndDeletedAccounts(t *testing.T) {
	// given three readers following the writer
	w := newStoryWorld(t)
	ctx := context.Background()
	writer, err := w.repos.User.GetByID(ctx, w.author)
	require.NoError(t, err)
	readers := []uuid.UUID{daotest.CreateUser(t, w.repos).ID, daotest.CreateUser(t, w.repos).ID, daotest.CreateUser(t, w.repos).ID}
	for _, reader := range readers {
		require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader, TargetKind: spec.SubscriptionUser, TargetID: w.author}))
	}

	// when one unfollows and another deletes their account
	_, err = w.repos.Subscription.Unsubscribe(ctx, spec.SubscriptionRef{UserID: readers[0], TargetKind: spec.SubscriptionUser, TargetID: w.author})
	require.NoError(t, err)
	w.exec(t, `DELETE FROM users WHERE id = $1`, readers[1])

	// then
	profile, err := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username})
	require.NoError(t, err)
	assert.Equal(t, 1, profile.Stats.FollowerCount)
}
