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
