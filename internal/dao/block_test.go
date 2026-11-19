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
	storySubs, _ := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story}})
	assert.Empty(t, readerSubs)
	assert.Empty(t, authorSubs)
	assert.Equal(t, []uuid.UUID{bystander}, storySubs)
}
