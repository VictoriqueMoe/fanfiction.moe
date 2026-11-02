package admin

import (
	"testing"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"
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
	}

	svc := NewService(
		m.userRepo,
		m.searchRepo,
		m.roleRepo,
		m.auditRepo,
		m.inviteRepo,
		m.permRepo,
		session.NewManager(m.sessionRepo, m.settingsSvc),
		m.settingsSvc,
		m.emailSvc,
		m.authSvc,
	).(*service)

	return svc, m
}
