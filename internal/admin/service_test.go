package admin

import (
	"context"
	"testing"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/giphy/banlist"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type testMocks struct {
	userRepo    *repository.MockUserRepository
	searchRepo  *repository.MockSearchRepository
	roleRepo    *repository.MockRoleRepository
	auditRepo   *repository.MockAuditLogRepository
	inviteRepo  *repository.MockInviteRepository
	permRepo    *repository.MockPermissionRepository
	sessionRepo *repository.MockSessionRepository
	settingsSvc *settings.MockService
	emailSvc    *email.MockService
	authSvc     *auth.MockService
	bannedRepo  *repository.MockBannedGiphyRepository
}

func newTestService(t *testing.T) (*service, *testMocks) {
	m := &testMocks{
		userRepo:    repository.NewMockUserRepository(t),
		searchRepo:  repository.NewMockSearchRepository(t),
		roleRepo:    repository.NewMockRoleRepository(t),
		auditRepo:   repository.NewMockAuditLogRepository(t),
		inviteRepo:  repository.NewMockInviteRepository(t),
		permRepo:    repository.NewMockPermissionRepository(t),
		sessionRepo: repository.NewMockSessionRepository(t),
		settingsSvc: settings.NewMockService(t),
		emailSvc:    email.NewMockService(t),
		authSvc:     auth.NewMockService(t),
		bannedRepo:  repository.NewMockBannedGiphyRepository(t),
	}

	m.bannedRepo.EXPECT().List(mock.Anything).Return(nil, nil).Maybe()
	banlistSvc, err := banlist.NewService(context.Background(), m.bannedRepo)
	require.NoError(t, err)

	svc := NewService(
		m.userRepo,
		m.searchRepo,
		m.roleRepo,
		m.auditRepo,
		m.inviteRepo,
		m.permRepo,
		session.NewManager(m.sessionRepo, m.userRepo, authz.NewMockService(t), m.settingsSvc),
		m.settingsSvc,
		m.emailSvc,
		m.authSvc,
		banlistSvc,
	).(*service)

	return svc, m
}
