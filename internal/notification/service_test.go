package notification

import (
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification/push"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo     *repository.MockNotificationRepository
		users    *repository.MockUserRepository
		blocks   *repository.MockBlockRepository
		email    *email.MockService
		settings *settings.MockService
		pushed   [][]model.Notification
	}
)

func newTestService(t *testing.T, hub *ws.Hub) (Service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:     repository.NewMockNotificationRepository(t),
		users:    repository.NewMockUserRepository(t),
		blocks:   repository.NewMockBlockRepository(t),
		email:    email.NewMockService(t),
		settings: settings.NewMockService(t),
	}

	pushSvc := push.NewMockService(t)
	pushSvc.EXPECT().Send(mock.Anything, mock.Anything).Run(func(_ context.Context, notifications []model.Notification) {
		m.pushed = append(m.pushed, notifications)
	}).Return().Maybe()

	return NewService(m.repo, m.users, m.blocks, hub, m.email, pushSvc, m.settings), m
}

func TestNotify_WithholdsTheNotificationWhenTheBlockCheckFails(t *testing.T) {
	// given
	svc, m := newTestService(t, ws.NewHub())
	recipient := uuid.New()
	actor := uuid.New()
	m.blocks.EXPECT().IsBlockedEither(mock.Anything, spec.BlockPairSpec{UserA: recipient, UserB: actor}).Return(false, errors.New("valkey down"))

	// when
	err := svc.Notify(context.Background(), dto.NotifyParams{RecipientID: recipient, ActorID: actor, Type: dto.NotifFanficCommented})

	// then nothing is created, because Create is never expected
	assert.NoError(t, err)
	assert.Empty(t, m.pushed)
}

func TestNotify_SendsTheSavedNotificationToTheRecipientsPhones(t *testing.T) {
	// given
	svc, m := newTestService(t, ws.NewHub())
	saved := model.Notification{ID: 7, UserID: uuid.New(), Type: dto.NotifFanficCommented, Count: 1}
	m.blocks.EXPECT().IsBlockedEither(mock.Anything, mock.Anything).Return(false, nil)
	m.repo.EXPECT().Create(mock.Anything, mock.Anything).Return(&saved, nil)
	m.repo.EXPECT().UnreadCount(mock.Anything, saved.UserID).Return(1, nil)

	// when
	err := svc.Notify(t.Context(), dto.NotifyParams{RecipientID: saved.UserID, ActorID: uuid.New(), Type: dto.NotifFanficCommented})

	// then
	require.NoError(t, err)
	assert.Equal(t, [][]model.Notification{{saved}}, m.pushed)
}

func TestNotifyMany_SendsABatchToPhonesInOneGo(t *testing.T) {
	// given
	svc, m := newTestService(t, ws.NewHub())
	first := model.Notification{ID: 1, UserID: uuid.New(), Type: dto.NotifCharactersReady, Count: 1}
	second := model.Notification{ID: 2, UserID: uuid.New(), Type: dto.NotifCharactersReady, Count: 1}
	m.repo.EXPECT().CreateMany(mock.Anything, mock.Anything).Return([]model.Notification{first, second}, nil)
	m.repo.EXPECT().UnreadCount(mock.Anything, mock.Anything).Return(1, nil)

	// when
	svc.NotifyMany(t.Context(), []dto.NotifyParams{
		{RecipientID: first.UserID, Type: dto.NotifCharactersReady},
		{RecipientID: second.UserID, Type: dto.NotifCharactersReady},
	})

	// then
	assert.Equal(t, [][]model.Notification{{first, second}}, m.pushed)
}

func TestGet_FindsNothingThatBelongsToSomeoneElse(t *testing.T) {
	// given
	svc, m := newTestService(t, ws.NewHub())
	reader := uuid.New()
	m.repo.EXPECT().GetByID(mock.Anything, spec.NotificationLookup{ID: 7, UserID: reader}).Return(nil, nil)

	// when
	got, err := svc.Get(t.Context(), 7, reader)

	// then
	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, got)
}

func TestNotify_SavesItAndLooksUpTheNewUnreadCountToPush(t *testing.T) {
	// given
	svc, m := newTestService(t, ws.NewHub())
	recipient := uuid.New()
	actor := uuid.New()
	m.blocks.EXPECT().IsBlockedEither(mock.Anything, mock.Anything).Return(false, nil)
	m.repo.EXPECT().Create(mock.Anything, spec.NewNotification{UserID: recipient, ActorID: actor, Type: dto.NotifFanficCommented}).
		Return(&model.Notification{ID: 7, UserID: recipient, Type: dto.NotifFanficCommented, Actor: model.UserSummary{ID: actor}}, nil)
	m.repo.EXPECT().UnreadCount(mock.Anything, recipient).Return(3, nil)

	// when
	err := svc.Notify(context.Background(), dto.NotifyParams{RecipientID: recipient, ActorID: actor, Type: dto.NotifFanficCommented})

	// then
	require.NoError(t, err)
}

func TestNotify_SavesNoActorForAnAnonymousWriterButStillHonoursTheirBlocks(t *testing.T) {
	// given
	svc, m := newTestService(t, ws.NewHub())
	recipient := uuid.New()
	writer := uuid.New()
	m.blocks.EXPECT().IsBlockedEither(mock.Anything, spec.BlockPairSpec{UserA: recipient, UserB: writer}).Return(false, nil)
	m.repo.EXPECT().Create(mock.Anything, spec.NewNotification{UserID: recipient, Type: dto.NotifFanficCommentReply}).
		Return(&model.Notification{ID: 8, UserID: recipient, Type: dto.NotifFanficCommentReply}, nil)
	m.repo.EXPECT().UnreadCount(mock.Anything, recipient).Return(1, nil)

	// when
	err := svc.Notify(context.Background(), dto.NotifyParams{RecipientID: recipient, ActorID: writer, HideActor: true, Type: dto.NotifFanficCommentReply})

	// then
	require.NoError(t, err)
}

func TestMarkAllRead_LooksUpTheNewCountSoOtherTabsClearTheirBell(t *testing.T) {
	// given
	svc, m := newTestService(t, ws.NewHub())
	reader := uuid.New()
	m.repo.EXPECT().MarkAllRead(mock.Anything, reader).Return(nil)
	m.repo.EXPECT().UnreadCount(mock.Anything, reader).Return(0, nil)

	// when
	err := svc.MarkAllRead(context.Background(), reader)

	// then
	require.NoError(t, err)
}

func TestNotify_SkipsTheActorsOwnActions(t *testing.T) {
	// given
	svc, _ := newTestService(t, ws.NewHub())
	same := uuid.New()

	// when
	err := svc.Notify(context.Background(), dto.NotifyParams{RecipientID: same, ActorID: same, Type: dto.NotifCommentLiked})

	// then
	assert.NoError(t, err)
}
