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
	member, memberErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, ViewerID: reader.ID})
	self, selfErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, ViewerID: w.author})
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
