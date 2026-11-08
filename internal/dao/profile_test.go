package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model/spec"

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
	_, anonymous, anonErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username})
	_, member, memberErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, ViewerID: reader.ID})
	_, self, selfErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: writer.Username, ViewerID: w.author})
	missing, _, missingErr := w.repos.User.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: "nobody-here"})

	// then
	require.NoError(t, anonErr)
	require.NoError(t, memberErr)
	require.NoError(t, selfErr)
	require.NoError(t, missingErr)
	assert.Nil(t, missing)
	assert.Equal(t, 1, anonymous.StoryCount)
	assert.Equal(t, 1, anonymous.BookmarkCount)
	assert.Equal(t, 2, member.StoryCount)
	assert.Equal(t, 1, member.BookmarkCount, "a private bookmark is the writer's alone")
	assert.Equal(t, 3, self.StoryCount, "writers see their own drafts")
	assert.Equal(t, 2, self.BookmarkCount)
	assert.Equal(t, 1, self.SeriesCount)
	assert.Equal(t, 1, self.UniverseCount)
	assert.Equal(t, 1, self.FollowerCount)
}

func TestUniverseDAO_ListsOneOwnersUniverses(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	mine := newUniverse(t, w, "Lantern Isles")
	other := daotest.CreateUser(t, w.repos)
	_, err := w.repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: other.ID, Name: "Glass Harbour"})
	require.NoError(t, err)

	// when
	listed, total, listErr := w.repos.Category.ListUniverses(ctx, spec.UniversePage{OwnerID: &w.author, Limit: 10})
	everyone, everyTotal, everyErr := w.repos.Category.ListUniverses(ctx, spec.UniversePage{Limit: 10})

	// then
	require.NoError(t, listErr)
	require.NoError(t, everyErr)
	assert.Equal(t, 1, total)
	require.Len(t, listed, 1)
	assert.Equal(t, mine, listed[0].ID)
	assert.Equal(t, 2, everyTotal)
	assert.Len(t, everyone, 2)
}
