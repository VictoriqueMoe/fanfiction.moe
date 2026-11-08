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

func TestSubscriptionDAO_KeepsAFandomsFollowerCount(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	first, second := daotest.CreateUser(t, w.repos).ID, daotest.CreateUser(t, w.repos).ID
	followers := func() int {
		var count int
		require.NoError(t, w.repos.DB().QueryRowContext(ctx, "SELECT follower_count FROM categories WHERE id = $1", w.category).Scan(&count))

		return count
	}
	ref := func(user uuid.UUID) spec.SubscriptionRef {
		return spec.SubscriptionRef{UserID: user, TargetKind: spec.SubscriptionFandom, TargetID: w.category}
	}

	// when two readers follow, one of them twice
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, ref(first)))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, ref(first)))
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, ref(second)))

	// then
	assert.Equal(t, 2, followers())

	// when one leaves
	_, err := w.repos.Subscription.Unsubscribe(ctx, ref(first))

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, followers())

	// when the other's account goes
	_, err = w.repos.DB().ExecContext(ctx, "DELETE FROM users WHERE id = $1", second)

	// then
	require.NoError(t, err)
	assert.Equal(t, 0, followers())
}

func TestSubscriptionDAO_ListsFollowedFandomsWithTheirNames(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos).ID
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader, TargetKind: spec.SubscriptionFandom, TargetID: w.category}))

	// when
	fandoms, err := w.repos.Subscription.ListOfKind(ctx, spec.SubscriptionPage{UserID: reader, Kind: spec.SubscriptionFandom, Limit: 20})
	require.NoError(t, err)
	counts, countErr := w.repos.Subscription.CountByKind(ctx, reader)

	// then
	require.NoError(t, countErr)
	require.Len(t, fandoms, 1)
	assert.Equal(t, "GOSICK", fandoms[0].Title)
	assert.Equal(t, map[string]int{"fandom": 1}, counts)
}

func TestSubscriptionDAO_ForgetsSubscriptionsToADeletedFandom(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	empty := daotest.CreateCategory(t, w.repos, w.author, "Short Lived")
	reader := daotest.CreateUser(t, w.repos).ID
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionFandom, TargetID: empty}
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader, TargetKind: target.TargetKind, TargetID: empty}))

	// when
	_, err := w.repos.DB().ExecContext(ctx, "DELETE FROM categories WHERE id = $1", empty)
	require.NoError(t, err)
	after, listErr := w.repos.Subscription.ListSubscriberIDs(ctx, target)

	// then
	require.NoError(t, listErr)
	assert.Empty(t, after)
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
	stories, err := w.repos.Subscription.ListOfKind(ctx, spec.SubscriptionPage{UserID: reader, Kind: spec.SubscriptionFanfic, Limit: 20})
	require.NoError(t, err)
	counts, countErr := w.repos.Subscription.CountByKind(ctx, reader)

	// then
	require.NoError(t, countErr)
	require.Len(t, stories, 1)
	assert.Equal(t, "The Grey Wolf", stories[0].Title)
	assert.Equal(t, map[string]int{"fanfic": 1, "character": 1}, counts)
}
