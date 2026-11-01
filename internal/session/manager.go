package session

import (
	"context"
	"fmt"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/token"

	"github.com/gofiber/fiber/v3"
)

type (
	Manager struct {
		*cookie.Builder

		repo        repository.SessionRepository
		settingsSvc settings.Service
	}
)

const (
	cookieName        = "ffm_session"
	sessionDay        = 24 * time.Hour
	defaultDuration   = 30 * sessionDay
	TransientLifetime = 24 * time.Hour
)

func NewManager(repo repository.SessionRepository, settingsSvc settings.Service) *Manager {
	m := &Manager{repo: repo, settingsSvc: settingsSvc}
	m.Builder = cookie.NewBuilder(settingsSvc, cookieName, m.lifetime)

	return m
}

func (m *Manager) Issue(ctx context.Context, remember bool) (string, time.Time, error) {
	drawn, err := token.New()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("draw a session token: %w", err)
	}

	if !remember {
		return drawn, time.Now().Add(TransientLifetime), nil
	}

	return drawn, time.Now().Add(m.lifetime(ctx)), nil
}

func (m *Manager) Create(ctx context.Context, grant spec.SessionGrant) (string, error) {
	issued, expiresAt, err := m.Issue(ctx, grant.Remember)
	if err != nil {
		return "", err
	}

	if err := m.repo.Create(ctx, spec.NewSession{Token: issued, UserID: grant.UserID, ExpiresAt: expiresAt}); err != nil {
		return "", err
	}

	return issued, nil
}

func (m *Manager) GrantCookie(ctx context.Context, value string, remember bool) (*fiber.Cookie, error) {
	if remember {
		return m.Cookie(ctx, value)
	}

	return m.BrowserCookie(ctx, value)
}

func (m *Manager) Delete(ctx context.Context, presented string) error {
	if presented == "" {
		return nil
	}

	return m.repo.Delete(ctx, presented)
}

func (m *Manager) DeleteAllForUserExcept(ctx context.Context, s spec.SessionDeletionExcept) error {
	if s.KeepToken == "" {
		return m.repo.DeleteAllForUser(ctx, s.UserID)
	}

	return m.repo.DeleteAllForUserExcept(ctx, s)
}

func (m *Manager) lifetime(ctx context.Context) time.Duration {
	days := m.settingsSvc.GetInt(ctx, config.SettingSessionDurationDays)
	if days < 1 {
		return defaultDuration
	}

	return time.Duration(days) * sessionDay
}
