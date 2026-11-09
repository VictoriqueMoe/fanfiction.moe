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
	// given a letter with a picture
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)
	msg, err := repos.Chat.InsertMessageAndMarkRead(ctx, spec.NewChatMessage{RoomID: room.ID, SenderID: alice, Body: "Look"})
	require.NoError(t, err)
	_, err = repos.Chat.AddMessageMedia(ctx, spec.NewMedia{TargetID: msg.ID, MediaURL: "/uploads/chat/a.webp"})
	require.NoError(t, err)

	// when
	byPicture, pictureErr := repos.Chat.GetMediaRoom(ctx, "/uploads/chat/a.webp")
	_, missingErr := repos.Chat.GetMediaRoom(ctx, "/uploads/chat/nobody.webp")

	// then
	require.NoError(t, pictureErr)
	assert.Equal(t, room.ID, byPicture)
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

func TestChatDAO_AMessageComesWholeWithItsPictures(t *testing.T) {
	// given a letter with two pictures
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)
	message := spec.NewChatMessage{RoomID: room.ID, SenderID: alice, Body: "Look", ClientNonce: "nonce-0123456789ab"}
	msg, err := repos.Chat.InsertMessageAndMarkRead(ctx, message)
	require.NoError(t, err)
	_, err = repos.Chat.AddMessageMedia(ctx, spec.NewMedia{TargetID: msg.ID, MediaURL: "/uploads/chat/b.webp", SortOrder: 1})
	require.NoError(t, err)
	_, err = repos.Chat.AddMessageMedia(ctx, spec.NewMedia{TargetID: msg.ID, MediaURL: "/uploads/chat/a.webp", SortOrder: 0})
	require.NoError(t, err)

	// when
	byID, byIDErr := repos.Chat.GetMessageByID(ctx, msg.ID)
	edited, editErr := repos.Chat.EditMessage(ctx, spec.ChatMessageUpdate{MessageID: msg.ID, Body: "Look again"})
	_, replayErr := repos.Chat.InsertMessageAndMarkRead(ctx, message)

	// then
	require.NoError(t, byIDErr)
	require.NoError(t, editErr)
	require.Len(t, byID.Media, 2)
	assert.Equal(t, "/uploads/chat/a.webp", byID.Media[0].MediaURL)
	assert.Equal(t, msg.ID, byID.Media[0].TargetID)
	assert.Equal(t, "Look again", edited.Body)
	require.NotNil(t, edited.EditedAt)
	assert.Equal(t, alice, edited.Sender.ID)
	assert.Len(t, edited.Media, 2)
	var replay *daoerr.ChatMessageReplayError
	require.True(t, errors.As(replayErr, &replay))
	assert.Len(t, replay.Existing.Media, 2)
}

func TestChatDAO_EditMessage_FindsNothingToEdit(t *testing.T) {
	// given
	repos, _, _ := newDMPair(t)

	// when
	edited, err := repos.Chat.EditMessage(context.Background(), spec.ChatMessageUpdate{MessageID: uuid.New(), Body: "Changed"})

	// then
	require.NoError(t, err)
	assert.Nil(t, edited)
}

func TestChatDAO_ARoomComesWholeWithItsMembersViewerFirst(t *testing.T) {
	// given
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)

	// when
	byID, byIDErr := repos.Chat.GetRoomByID(ctx, spec.ChatRoomViewer{RoomID: room.ID, ViewerID: bob})
	byPair, byPairErr := repos.Chat.GetDMRoom(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})

	// then
	require.NoError(t, byIDErr)
	require.NoError(t, byPairErr)
	require.Len(t, byID.Members, 2)
	assert.Equal(t, []uuid.UUID{bob, alice}, []uuid.UUID{byID.Members[0].ID, byID.Members[1].ID})
	assert.NotEmpty(t, byID.Members[0].Username)
	assert.NotEmpty(t, byID.Members[0].CreatedAt)
	assert.Nil(t, byID.Members[0].BannedAt)
	require.Len(t, byPair.Members, 2)
	assert.Equal(t, room.ID, byPair.ID)
	assert.Equal(t, alice, byPair.Members[0].ID)
}

func TestChatDAO_GetDMRoom_IsNothingForAnyoneWhoLeftOrNeverWrote(t *testing.T) {
	// given
	repos, alice, bob := newDMPair(t)
	ctx := context.Background()
	stranger := daotest.CreateUser(t, repos).ID
	room, err := repos.Chat.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: alice, UserB: bob})
	require.NoError(t, err)
	require.NoError(t, repos.Chat.RemoveMember(ctx, spec.ChatMemberRef{RoomID: room.ID, UserID: bob}))

	// when
	left, leftErr := repos.Chat.GetDMRoom(ctx, spec.ChatDMPair{UserA: bob, UserB: alice})
	never, neverErr := repos.Chat.GetDMRoom(ctx, spec.ChatDMPair{UserA: alice, UserB: stranger})

	// then
	require.NoError(t, leftErr)
	require.NoError(t, neverErr)
	assert.Nil(t, left)
	assert.Nil(t, never)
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
	_, err = repos.Chat.AddMessageMedia(ctx, spec.NewMedia{TargetID: msg.ID, MediaURL: "/uploads/chat/a.webp"})
	require.NoError(t, err)

	// when
	paths, err := repos.Chat.DeleteRoomWithMessages(ctx, room.ID)
	gone, getErr := repos.Chat.GetRoomByID(ctx, spec.ChatRoomViewer{RoomID: room.ID, ViewerID: alice})

	// then
	require.NoError(t, err)
	require.NoError(t, getErr)
	assert.ElementsMatch(t, []string{"/uploads/chat/a.webp"}, paths)
	assert.Nil(t, gone)
}
