package admin

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateInvite_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()

	var created spec.NewInvite
	m.inviteRepo.EXPECT().Create(mock.Anything, mock.Anything).Run(func(_ context.Context, s spec.NewInvite, _ ...*sql.Tx) {
		created = s
	}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, mock.MatchedBy(func(entry audit.NewEntry) bool {
		return entry.Action == audit.ActionCreateInvite && entry.TargetType == audit.TargetInvite && entry.TargetID == created.Code
	})).Return(nil)

	// when
	got, err := svc.CreateInvite(context.Background(), actor)

	// then the code carries 128 random bits, too many to guess through sign-up
	require.NoError(t, err)
	assert.Len(t, got.Code, 26)
	assert.Equal(t, got.Code, created.Code)
	assert.Equal(t, actor, created.CreatedBy)
}

func TestCreateInvite_DrawsAFreshCodeEachTime(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.inviteRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	// when
	first, firstErr := svc.CreateInvite(context.Background(), uuid.New())
	second, secondErr := svc.CreateInvite(context.Background(), uuid.New())

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.NotEqual(t, first.Code, second.Code)
}

func TestCreateInvite_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.inviteRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(errors.New("boom"))

	// when
	_, err := svc.CreateInvite(context.Background(), uuid.New())

	// then
	require.Error(t, err)
}

func TestListInvites_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	usedBy := uuid.New()
	m.inviteRepo.EXPECT().List(mock.Anything, spec.InviteListQuery{Limit: 50, Offset: 0}).Return([]model.Invite{
		{Code: "abcd1234", CreatedBy: uuid.New(), UsedBy: &usedBy, UsedAt: new("2026-01-01"), CreatedAt: "2025-12-01"},
		{Code: "efgh5678", CreatedBy: uuid.New(), CreatedAt: "2025-12-02"},
	}, 2, nil)

	// when
	got, err := svc.ListInvites(context.Background(), bounds.NewPage(50, 0))

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, got.Total)
	require.Len(t, got.Invites, 2)
	assert.Equal(t, &usedBy, got.Invites[0].UsedBy)
	assert.Nil(t, got.Invites[1].UsedBy)
}

func TestListInvites_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.inviteRepo.EXPECT().List(mock.Anything, mock.Anything).Return(nil, 0, errors.New("boom"))

	// when
	_, err := svc.ListInvites(context.Background(), bounds.NewPage(50, 0))

	// then
	require.Error(t, err)
}

func TestDeleteInvite_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	m.inviteRepo.EXPECT().Delete(mock.Anything, "abcd1234").Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionDeleteInvite, TargetType: audit.TargetInvite, TargetID: "abcd1234"}).Return(nil)

	// when
	err := svc.DeleteInvite(context.Background(), actor, "abcd1234")

	// then
	require.NoError(t, err)
}

func TestDeleteInvite_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.inviteRepo.EXPECT().Delete(mock.Anything, "abcd1234").Return(errors.New("boom"))

	// when
	err := svc.DeleteInvite(context.Background(), uuid.New(), "abcd1234")

	// then
	require.Error(t, err)
}
