package dao_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newDMPair(t *testing.T) (*repository.Repositories, uuid.UUID, uuid.UUID) {
	t.Helper()

	repos := daotest.NewRepos(t)

	return repos, daotest.CreateUser(t, repos).ID, daotest.CreateUser(t, repos).ID
}

func TestChatRepository_CreateDMRoomAtomic_ReusesTheRoomForThePairInEitherOrder(t *testing.T) {
	// given
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()

	// when
	first, firstErr := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	second, secondErr := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: bob, UserB: alice})
	members, membersErr := repos.Chat.GetRoomMembers(ctx, first.ID)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	require.NoError(t, membersErr)
	assert.Equal(t, first.ID, second.ID)
	assert.ElementsMatch(t, []uuid.UUID{alice, bob}, members)
}

func TestChatRepository_CreateDMRoomAtomic_BringsBackAMemberWhoLeft(t *testing.T) {
	// given
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)
	require.NoError(t, repos.Chat.RemoveMember(ctx, spec.ChatMemberRef{RoomID: room.ID, UserID: bob}))

	// when
	_, err = repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	bobIsBack, memberErr := repos.Chat.IsMember(ctx, spec.ChatMemberRef{RoomID: room.ID, UserID: bob})

	// then
	require.NoError(t, err)
	require.NoError(t, memberErr)
	assert.True(t, bobIsBack)
}

func TestChatRepository_UnreadCountFollowsMessagesAndReads(t *testing.T) {
	// given
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)

	// when alice writes
	_, err = repos.Chat.InsertMessageAndMarkRead(ctx, spec.NewChatMessage{RoomID: room.ID, SenderID: alice, Body: "Hello"})
	require.NoError(t, err)
	aliceUnread, _ := repos.Chat.CountUnreadRoomsForUser(ctx, alice)
	bobUnread, _ := repos.Chat.CountUnreadRoomsForUser(ctx, bob)
	time.Sleep(10 * time.Millisecond)
	require.NoError(t, repos.Chat.MarkRoomRead(ctx, spec.ChatMemberRef{RoomID: room.ID, UserID: bob}))
	bobAfterReading, _ := repos.Chat.CountUnreadRoomsForUser(ctx, bob)
	seen, seenErr := repos.Chat.GetRoomByID(ctx, spec.ChatRoomViewer{RoomID: room.ID, ViewerID: alice})

	// then
	assert.Equal(t, 0, aliceUnread, "the sender's own message is read")
	assert.Equal(t, 1, bobUnread)
	assert.Equal(t, 0, bobAfterReading)
	require.NoError(t, seenErr)
	require.NotNil(t, seen.OtherLastReadAt, "alice can see when bob read the conversation")
}

func TestChatDAO_FindsTheConversationALettersPictureBelongsTo(t *testing.T) {
	// given a letter with a picture and its thumbnail
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)
	msg, err := repos.Chat.InsertMessageAndMarkRead(ctx, spec.NewChatMessage{RoomID: room.ID, SenderID: alice, Body: "Look"})
	require.NoError(t, err)
	_, err = repos.Chat.AddMessageMedia(ctx, spec.NewMedia{TargetID: msg.ID, MediaURL: "/uploads/chat/a.webp", MediaType: "image", ThumbnailURL: "/uploads/chat/a_thumb.webp"})
	require.NoError(t, err)

	// when
	byPicture, pictureErr := repos.Chat.GetMediaRoom(ctx, "/uploads/chat/a.webp")
	byThumbnail, thumbnailErr := repos.Chat.GetMediaRoom(ctx, "/uploads/chat/a_thumb.webp")
	_, missingErr := repos.Chat.GetMediaRoom(ctx, "/uploads/chat/nobody.webp")

	// then
	require.NoError(t, pictureErr)
	require.NoError(t, thumbnailErr)
	assert.Equal(t, room.ID, byPicture)
	assert.Equal(t, room.ID, byThumbnail)
	assert.ErrorIs(t, missingErr, daoerr.ErrNotFound)
}

func TestChatRepository_ReplaysAMessageSentTwiceWithTheSameNonce(t *testing.T) {
	// given
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)
	message := spec.NewChatMessage{RoomID: room.ID, SenderID: alice, Body: "Once", ClientNonce: "nonce-0123456789ab"}
	first, err := repos.Chat.InsertMessageAndMarkRead(ctx, message)
	require.NoError(t, err)

	// when
	_, err = repos.Chat.InsertMessageAndMarkRead(ctx, message)

	// then
	var replay *daoerr.ChatMessageReplayError
	require.True(t, errors.As(err, &replay))
	assert.Equal(t, first.ID, replay.Existing.ID)
}

func TestChatDAO_GetMessagesBefore_PagesBackwardsInOrder(t *testing.T) {
	// given five messages
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)
	for _, body := range []string{"one", "two", "three", "four", "five"} {
		_, err := repos.Chat.InsertMessageAndMarkRead(ctx, spec.NewChatMessage{RoomID: room.ID, SenderID: alice, Body: body})
		require.NoError(t, err)
	}

	// when the newest two are read, then the two before them
	latest, latestErr := repos.Chat.GetMessagesBefore(ctx, spec.ChatMessageCursorPage{RoomID: room.ID, ViewerID: bob, BeforeTime: time.Now().Add(time.Minute), Limit: 2})
	require.NoError(t, latestErr)
	require.Len(t, latest, 2)
	older, olderErr := repos.Chat.GetMessagesBefore(ctx, spec.ChatMessageCursorPage{RoomID: room.ID, ViewerID: bob, BeforeTime: latest[0].CreatedAt, BeforeID: latest[0].ID.String(), Limit: 2})

	// then
	require.NoError(t, olderErr)
	assert.Equal(t, []string{"four", "five"}, []string{latest[0].Body, latest[1].Body})
	require.Len(t, older, 2)
	assert.Equal(t, []string{"two", "three"}, []string{older[0].Body, older[1].Body})
}

func TestChatRepository_DeleteRoomWithMessagesRemovesTheConversation(t *testing.T) {
	// given
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)
	msg, err := repos.Chat.InsertMessageAndMarkRead(ctx, spec.NewChatMessage{RoomID: room.ID, SenderID: alice, Body: "Look"})
	require.NoError(t, err)
	_, err = repos.Chat.AddMessageMedia(ctx, spec.NewMedia{TargetID: msg.ID, MediaURL: "/uploads/chat/a.webp", MediaType: "image", ThumbnailURL: "/uploads/chat/a_thumb.webp"})
	require.NoError(t, err)

	// when
	paths, err := repos.Chat.DeleteRoomWithMessages(ctx, room.ID)
	gone, getErr := repos.Chat.GetRoomByID(ctx, spec.ChatRoomViewer{RoomID: room.ID, ViewerID: alice})

	// then
	require.NoError(t, err)
	require.NoError(t, getErr)
	assert.ElementsMatch(t, []string{"/uploads/chat/a.webp", "/uploads/chat/a_thumb.webp"}, paths)
	assert.Nil(t, gone)
}
