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
	own, ownTotal, _, ownErr := w.repos.Bookmark.ListByUser(ctx, spec.BookmarkPage{UserID: reader, Reader: spec.Reader{ID: reader}, IncludePrivate: true, Limit: 10})
	public, publicTotal, _, publicErr := w.repos.Bookmark.ListByUser(ctx, spec.BookmarkPage{UserID: reader, Reader: spec.Reader{ID: uuid.Nil}, Limit: 10})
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
