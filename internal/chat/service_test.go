package chat

import (
	"context"
	"testing"
	"time"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		chat          *repository.MockChatRepository
		users         *repository.MockUserRepository
		roles         *repository.MockRoleRepository
		subscriptions *repository.MockSubscriptionRepository
		notify        *notification.MockService
		block         *block.MockService
		hub           *ws.Hub
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		chat:          repository.NewMockChatRepository(t),
		users:         repository.NewMockUserRepository(t),
		roles:         repository.NewMockRoleRepository(t),
		subscriptions: repository.NewMockSubscriptionRepository(t),
		notify:        notification.NewMockService(t),
		block:         block.NewMockService(t),
		hub:           ws.NewHub(),
	}

	svc := NewService(m.chat, m.users, m.roles, m.subscriptions, m.notify, m.block, upload.NewMockService(t), nil, settings.NewMockService(t), m.hub, contentfilter.New(slursrule.New()))

	return svc.(*service), m
}

func member(id uuid.UUID, dmsFrom string) *model.User {
	return &model.User{ID: id, Username: "member-" + id.String()[:8], DMsFrom: dmsFrom}
}

func TestResolveDMRoom_RefusesMessagingYourself(t *testing.T) {
	// given
	svc, _ := newTestService(t)
	me := uuid.New()

	// when
	_, err := svc.ResolveDMRoom(context.Background(), me, me)

	// then
	assert.ErrorIs(t, err, ErrCannotDMSelf)
}

func TestResolveDMRoom_FollowsTheRecipientsChoiceForANewConversation(t *testing.T) {
	// given
	sender, recipient := uuid.New(), uuid.New()

	tests := []struct {
		name    string
		dmsFrom string
		follows *bool
		wantErr error
	}{
		{name: "everyone", dmsFrom: dto.DMsFromEveryone},
		{name: "nobody", dmsFrom: dto.DMsFromNobody, wantErr: ErrDmsDisabled},
		{name: "people they follow, and they follow the sender", dmsFrom: dto.DMsFromFollowing, follows: new(true)},
		{name: "people they follow, and they do not follow the sender", dmsFrom: dto.DMsFromFollowing, follows: new(false), wantErr: ErrDmsDisabled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, m := newTestService(t)
			m.users.EXPECT().GetByID(mock.Anything, recipient).Return(member(recipient, tt.dmsFrom), nil)
			m.block.EXPECT().IsBlockedEither(mock.Anything, sender, recipient).Return(false, nil)
			m.chat.EXPECT().FindDMRoom(mock.Anything, spec.ChatDMPair{UserA: sender, UserB: recipient}).Return(uuid.Nil, nil)
			if tt.follows != nil {
				m.subscriptions.EXPECT().IsSubscribed(mock.Anything, spec.SubscriptionRef{UserID: recipient, TargetKind: spec.SubscriptionUser, TargetID: sender}).Return(*tt.follows, nil)
			}

			// when
			got, err := svc.ResolveDMRoom(context.Background(), sender, recipient)

			// then
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Nil(t, got.Room)
		})
	}
}

func TestResolveDMRoom_LetsAnExistingConversationContinueWhateverTheChoice(t *testing.T) {
	// given
	svc, m := newTestService(t)
	sender, recipient := uuid.New(), uuid.New()
	roomID := uuid.New()
	m.users.EXPECT().GetByID(mock.Anything, recipient).Return(member(recipient, dto.DMsFromNobody), nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, sender, recipient).Return(false, nil)
	m.chat.EXPECT().FindDMRoom(mock.Anything, spec.ChatDMPair{UserA: sender, UserB: recipient}).Return(roomID, nil)
	m.chat.EXPECT().GetRoomByID(mock.Anything, spec.ChatRoomViewer{RoomID: roomID, ViewerID: sender}).Return(&model.ChatRoomRow{ID: roomID, IsMember: true, OtherUserID: &recipient}, nil)
	m.users.EXPECT().GetByIDs(mock.Anything, []uuid.UUID{sender, recipient}).Return([]model.User{*member(sender, dto.DMsFromEveryone), *member(recipient, dto.DMsFromNobody)}, nil)

	// when
	got, err := svc.ResolveDMRoom(context.Background(), sender, recipient)

	// then
	require.NoError(t, err)
	require.NotNil(t, got.Room)
	assert.Equal(t, roomID, got.Room.ID)
	assert.Len(t, got.Room.Members, 2)
}

func TestResolveDMRoom_RefusesABlockedPair(t *testing.T) {
	// given
	svc, m := newTestService(t)
	sender, recipient := uuid.New(), uuid.New()
	m.users.EXPECT().GetByID(mock.Anything, recipient).Return(member(recipient, dto.DMsFromEveryone), nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, sender, recipient).Return(true, nil)

	// when
	_, err := svc.ResolveDMRoom(context.Background(), sender, recipient)

	// then
	assert.ErrorIs(t, err, ErrUserBlocked)
}

func TestSendDMMessage_LetsALockedAccountWriteOnlyToStaff(t *testing.T) {
	// given
	svc, m := newTestService(t)
	sender, recipient := uuid.New(), uuid.New()
	m.users.EXPECT().IsLocked(mock.Anything, sender).Return(true, nil)
	m.roles.EXPECT().GetRoles(mock.Anything, []uuid.UUID{recipient}).Return(map[uuid.UUID]role.Role{}, nil)

	// when
	_, err := svc.SendDMMessage(context.Background(), sender, recipient, dto.SendDMRequest{Body: "Please unlock me"}, nil)

	// then
	assert.ErrorIs(t, err, ErrLockedNonStaffDM)
}

func TestSendMessage_NotifiesOnlyAMemberWhoIsNotLooking(t *testing.T) {
	// given
	svc, m := newTestService(t)
	sender, away, roomID := uuid.New(), uuid.New(), uuid.New()
	created := &model.ChatMessageRow{ID: uuid.New(), RoomID: roomID, SenderID: sender, Body: "Hello", CreatedAt: time.Now()}
	m.chat.EXPECT().IsMember(mock.Anything, spec.ChatMemberRef{RoomID: roomID, UserID: sender}).Return(true, nil)
	m.users.EXPECT().IsLocked(mock.Anything, sender).Return(false, nil)
	m.chat.EXPECT().GetRoomMembers(mock.Anything, roomID).Return([]uuid.UUID{sender, away}, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, sender, away).Return(false, nil)
	m.chat.EXPECT().InsertMessageAndMarkRead(mock.Anything, spec.NewChatMessage{RoomID: roomID, SenderID: sender, Body: "Hello"}).Return(created, nil)
	m.notify.EXPECT().NotifyMany(mock.Anything, []dto.NotifyParams{{
		RecipientID:   away,
		ActorID:       sender,
		Type:          dto.NotifChatMessage,
		ReferenceID:   roomID,
		ReferenceType: "chat_message:" + created.ID.String(),
	}}).Return()
	m.chat.EXPECT().CountUnreadRoomsForUser(mock.Anything, away).Return(1, nil)

	// when
	got, err := svc.SendMessage(context.Background(), sender, roomID, dto.SendMessageRequest{Body: "Hello"}, nil)
	svc.sideEffectsWG.Wait()

	// then
	require.NoError(t, err)
	assert.Equal(t, "Hello", got.Body)
}

func TestSendMessage_SkipsTheNotificationWhileTheRecipientHasTheConversationOpen(t *testing.T) {
	// given
	svc, m := newTestService(t)
	sender, reader, roomID := uuid.New(), uuid.New(), uuid.New()
	m.hub.AddViewer(roomID, reader)
	m.chat.EXPECT().IsMember(mock.Anything, spec.ChatMemberRef{RoomID: roomID, UserID: sender}).Return(true, nil)
	m.users.EXPECT().IsLocked(mock.Anything, sender).Return(false, nil)
	m.chat.EXPECT().GetRoomMembers(mock.Anything, roomID).Return([]uuid.UUID{sender, reader}, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, sender, reader).Return(false, nil)
	m.chat.EXPECT().InsertMessageAndMarkRead(mock.Anything, mock.Anything).Return(&model.ChatMessageRow{ID: uuid.New(), RoomID: roomID, SenderID: sender, Body: "Hi"}, nil)

	// when
	_, err := svc.SendMessage(context.Background(), sender, roomID, dto.SendMessageRequest{Body: "Hi"}, nil)
	svc.sideEffectsWG.Wait()

	// then no notification is expected by the mocks
	require.NoError(t, err)
}

func TestSendMessage_RefusesSomeoneOutsideTheConversation(t *testing.T) {
	// given
	svc, m := newTestService(t)
	stranger, roomID := uuid.New(), uuid.New()
	m.chat.EXPECT().IsMember(mock.Anything, spec.ChatMemberRef{RoomID: roomID, UserID: stranger}).Return(false, nil)

	// when
	_, err := svc.SendMessage(context.Background(), stranger, roomID, dto.SendMessageRequest{Body: "Let me in"}, nil)

	// then
	assert.ErrorIs(t, err, ErrNotMember)
}

func TestEditAndDelete_TouchOnlyYourOwnMessages(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author, other := uuid.New(), uuid.New()
	messageID := uuid.New()
	m.chat.EXPECT().GetMessageByID(mock.Anything, messageID).Return(&model.ChatMessageRow{ID: messageID, SenderID: author}, nil)

	// when
	_, editErr := svc.EditMessage(context.Background(), messageID, other, "Changed")
	deleteErr := svc.DeleteMessage(context.Background(), messageID, other)

	// then
	assert.ErrorIs(t, editErr, ErrMessageEditPermission)
	assert.ErrorIs(t, deleteErr, ErrMessageDeletePermission)
}

func TestGetMessagesBefore_RefusesABadCursor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	userID, roomID := uuid.New(), uuid.New()
	m.chat.EXPECT().IsMember(mock.Anything, spec.ChatMemberRef{RoomID: roomID, UserID: userID}).Return(true, nil)

	// when
	_, err := svc.GetMessagesBefore(context.Background(), userID, roomID, "yesterday", 20)

	// then
	assert.ErrorIs(t, err, ErrInvalidCursor)
}
