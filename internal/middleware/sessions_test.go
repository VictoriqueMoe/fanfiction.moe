package middleware

import (
	"testing"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/mock"
)

const (
	testCookieName = "ffm_session"
)

func newTestSessions(t *testing.T, settingsSvc *settings.MockService) (*session.Manager, *repository.MockSessionRepository) {
	t.Helper()

	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("http://localhost:4330").Maybe()

	repo := repository.NewMockSessionRepository(t)

	return session.NewManager(repo, repository.NewMockUserRepository(t), authz.NewMockService(t), settingsSvc), repo
}
