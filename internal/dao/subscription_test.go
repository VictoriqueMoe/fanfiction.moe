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
	before, err := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: target})
	require.NoError(t, err)

	// when
	_, err = w.repos.DB().ExecContext(ctx, "DELETE FROM fanfics WHERE id = $1", story)
	require.NoError(t, err)
	after, listErr := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: target})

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
	fandoms, err := w.repos.Subscription.ListOfKind(ctx, spec.SubscriptionPage{Reader: spec.Reader{ID: reader}, Kind: spec.SubscriptionFandom, Limit: 20})
	require.NoError(t, err)
	counts, countErr := w.repos.Subscription.CountByKind(ctx, spec.SubscriptionCounts{Reader: spec.Reader{ID: reader}})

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
	after, listErr := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: target})

	// then
	require.NoError(t, listErr)
	assert.Empty(t, after)
}

func TestSubscriptionDAO_LeavesOutFollowersWhoHideTheStorysLanguage(t *testing.T) {
	// given three followers of a writer: one reads every language, one Spanish, one English only
	w := newStoryWorld(t)
	ctx := context.Background()
	everything := daotest.CreateUser(t, w.repos).ID
	spanish := daotest.CreateUser(t, w.repos).ID
	english := daotest.CreateUser(t, w.repos).ID
	w.exec(t, `UPDATE users SET story_languages = '{es}' WHERE id = $1`, spanish)
	w.exec(t, `UPDATE users SET story_languages = '{en}' WHERE id = $1`, english)
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: w.author}
	for _, follower := range []uuid.UUID{everything, spanish, english} {
		require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: follower, TargetKind: target.TargetKind, TargetID: w.author}))
	}

	// when
	toldOfSpanish, spanishErr := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: target, StoryLanguage: "es"})
	toldOfAnything, anythingErr := w.repos.Subscription.ListSubscriberIDs(ctx, spec.SubscriberQuery{Target: target})

	// then
	require.NoError(t, spanishErr)
	require.NoError(t, anythingErr)
	assert.ElementsMatch(t, []uuid.UUID{everything, spanish}, toldOfSpanish)
	assert.ElementsMatch(t, []uuid.UUID{everything, spanish, english}, toldOfAnything)
}

func TestSubscriptionDAO_CountsTheFollowedStoriesTheReadersFiltersHide(t *testing.T) {
	// given a reader who reads English only, following an English and a Spanish story
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := spec.Reader{ID: daotest.CreateUser(t, w.repos).ID, Languages: []string{"en"}}
	english := w.story(t, "Lamps", nil)
	spanish := w.story(t, "Faroles", func(s *spec.NewFanfic) { s.Language = "es" })
	for _, story := range []uuid.UUID{english, spanish} {
		require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader.ID, TargetKind: spec.SubscriptionFanfic, TargetID: story}))
	}
	page := spec.SubscriptionPage{Reader: reader, Kind: spec.SubscriptionFanfic, Limit: 20}

	// when
	stories, listErr := w.repos.Subscription.ListOfKind(ctx, page)
	counts, countErr := w.repos.Subscription.CountByKind(ctx, spec.SubscriptionCounts{Reader: reader})
	hidden, hiddenErr := w.repos.Subscription.CountHiddenStories(ctx, page)

	// then
	require.NoError(t, listErr)
	require.NoError(t, countErr)
	require.NoError(t, hiddenErr)
	require.Len(t, stories, 1)
	assert.Equal(t, "Lamps", stories[0].Title)
	assert.Equal(t, map[string]int{"fanfic": 1}, counts)
	assert.Equal(t, 1, hidden)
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
	stories, err := w.repos.Subscription.ListOfKind(ctx, spec.SubscriptionPage{Reader: spec.Reader{ID: reader}, Kind: spec.SubscriptionFanfic, Limit: 20})
	require.NoError(t, err)
	counts, countErr := w.repos.Subscription.CountByKind(ctx, spec.SubscriptionCounts{Reader: spec.Reader{ID: reader}})

	// then
	require.NoError(t, countErr)
	require.Len(t, stories, 1)
	assert.Equal(t, "The Grey Wolf", stories[0].Title)
	assert.Equal(t, map[string]int{"fanfic": 1, "character": 1}, counts)
}
