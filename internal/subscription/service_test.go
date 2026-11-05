package subscription

import (
	"context"
	"testing"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		repo         *repository.MockSubscriptionRepository
		fanfics      *repository.MockFanficRepository
		series       *repository.MockSeriesRepository
		users        *repository.MockUserRepository
		block        *block.MockService
		notification *notification.MockService
	}
)

func newTestService(t *testing.T) (*service, *testMocks) {
	t.Helper()

	m := &testMocks{
		repo:         repository.NewMockSubscriptionRepository(t),
		fanfics:      repository.NewMockFanficRepository(t),
		series:       repository.NewMockSeriesRepository(t),
		users:        repository.NewMockUserRepository(t),
		block:        block.NewMockService(t),
		notification: notification.NewMockService(t),
	}

	return NewService(m.repo, m.fanfics, m.series, m.users, m.block, m.notification).(*service), m
}

func TestSubscribe_RefusesFollowingYourself(t *testing.T) {
	// given
	svc, _ := newTestService(t)
	me := uuid.New()

	// when
	err := svc.Subscribe(context.Background(), me, spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: me})

	// then
	assert.ErrorIs(t, err, ErrCannotFollowSelf)
}

func TestSubscribe_TreatsSomeoneElsesDraftAsMissing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := &model.FanficRow{ID: uuid.New(), UserID: uuid.New(), Status: draftStatus}
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)

	// when
	err := svc.Subscribe(context.Background(), reader, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story.ID})

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestSubscribe_RefusesWhenEitherSideBlocked(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	story := &model.FanficRow{ID: uuid.New(), UserID: uuid.New(), Status: "in_progress", Title: "Lanterns"}
	m.fanfics.EXPECT().GetByID(mock.Anything, story.ID).Return(story, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, story.UserID).Return(true, nil)

	// when
	err := svc.Subscribe(context.Background(), reader, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story.ID})

	// then
	assert.ErrorIs(t, err, block.ErrUserBlocked)
}

func TestSubscribe_FollowsAnAuthor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	reader := uuid.New()
	author := &model.User{ID: uuid.New(), Username: "marginalia"}
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: author.ID}
	m.users.EXPECT().GetByID(mock.Anything, author.ID).Return(author, nil)
	m.block.EXPECT().IsBlockedEither(mock.Anything, reader, author.ID).Return(false, nil)
	m.repo.EXPECT().Subscribe(mock.Anything, spec.SubscriptionRef{UserID: reader, TargetKind: spec.SubscriptionUser, TargetID: author.ID}).Return(nil)

	// when
	err := svc.Subscribe(context.Background(), reader, target)

	// then
	require.NoError(t, err)
}

func TestUnsubscribe_RefusesAnUnknownKind(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	err := svc.Unsubscribe(context.Background(), uuid.New(), spec.SubscriptionTarget{TargetKind: "tag", TargetID: uuid.New()})

	// then
	assert.ErrorIs(t, err, ErrUnknownKind)
}

func TestFanOut_TellsEverySubscriberOnceWithTheAuthorsName(t *testing.T) {
	// given
	svc, m := newTestService(t)
	author := &model.User{ID: uuid.New(), Username: "marginalia", DisplayName: "Marginalia"}
	first, second := uuid.New(), uuid.New()
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: uuid.New()}
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, target).Return([]uuid.UUID{first, second}, nil)
	m.users.EXPECT().GetByID(mock.Anything, author.ID).Return(author, nil)

	var sent []dto.NotifyParams
	m.notification.EXPECT().NotifyMany(mock.Anything, mock.Anything).Run(func(_ context.Context, params []dto.NotifyParams) {
		sent = params
	}).Return()

	// when
	svc.fanOut(context.Background(), target, dto.NotifyParams{Type: dto.NotifStoryUpdated, ActorID: author.ID, EmailAction: "posted chapter 2 of"})

	// then
	require.Len(t, sent, 2)
	assert.Equal(t, first, sent[0].RecipientID)
	assert.Equal(t, second, sent[1].RecipientID)
	assert.Equal(t, "Marginalia", sent[0].EmailActor)
	assert.Equal(t, dto.NotifStoryUpdated, sent[1].Type)
}

func TestFanOut_SendsNothingWithoutSubscribers(t *testing.T) {
	// given
	svc, m := newTestService(t)
	target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: uuid.New()}
	m.repo.EXPECT().ListSubscriberIDs(mock.Anything, target).Return(nil, nil)

	// when
	svc.fanOut(context.Background(), target, dto.NotifyParams{Type: dto.NotifAuthorPosted, ActorID: target.TargetID})

	// then no author lookup or notification is expected
}
