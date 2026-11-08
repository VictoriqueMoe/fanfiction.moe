package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model/spec"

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
