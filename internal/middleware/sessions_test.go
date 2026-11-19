package middleware

import (
	"testing"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/mock"
)

const (
	testCookieName = "ffm_session"
)

func newTestSessions(t *testing.T, settingsSvc *settings.MockService) (*session.Manager, *auth.MockService) {
	t.Helper()

	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("http://localhost:4330").Maybe()

	return session.NewManager(repository.NewMockSessionRepository(t), settingsSvc), auth.NewMockService(t)
}
