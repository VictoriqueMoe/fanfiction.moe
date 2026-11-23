package engines

import (
	"context"
	"fmt"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/token"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	Session struct {
		*cookie.Builder

		repo        repository.SessionRepository
		settingsSvc settings.Service
	}
)

const (
	SessionEngine     = "session"
	sessionCookieName = "ffm_session"
	sessionDay        = 24 * time.Hour
	defaultLifetime   = 30 * sessionDay
	transientLifetime = 24 * time.Hour
)

func NewSession(repo repository.SessionRepository, settingsSvc settings.Service) *Session {
	s := &Session{repo: repo, settingsSvc: settingsSvc}
	s.Builder = cookie.NewBuilder(settingsSvc, sessionCookieName, s.lifetime)

	return s
}

func (s *Session) Name() string {
	return SessionEngine
}

func (s *Session) User(ctx context.Context, presented string) (*model.User, error) {
	user, err := s.repo.GetUser(ctx, presented)
	if err != nil {
		return nil, fmt.Errorf("read session: %w", err)
	}

	return user, nil
}

func (s *Session) Grant(c fiber.Ctx, grant spec.LoginGrant) error {
	issued, err := token.New()
	if err != nil {
		return fmt.Errorf("draw a session token: %w", err)
	}

	lifetime := transientLifetime
	if grant.Remember {
		lifetime = s.lifetime(c.Context())
	}

	stored := spec.NewSession{Token: issued, UserID: grant.UserID, ExpiresAt: time.Now().Add(lifetime)}
	if err := s.repo.Create(c.Context(), stored); err != nil {
		return fmt.Errorf("store the session of user %s: %w", grant.UserID, err)
	}

	granted, err := s.grantCookie(c.Context(), issued, grant.Remember)
	if err != nil {
		return err
	}

	c.Cookie(granted)

	return nil
}

func (s *Session) Clear(c fiber.Ctx) error {
	expired, err := s.ExpiredCookie(c.Context())
	if err != nil {
		return err
	}

	c.Cookie(expired)

	return nil
}

func (s *Session) Revoke(ctx context.Context, presented string) error {
	if presented == "" {
		return nil
	}

	if err := s.repo.Delete(ctx, presented); err != nil {
		return fmt.Errorf("revoke the session: %w", err)
	}

	return nil
}

func (s *Session) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.DeleteAllForUser(ctx, userID); err != nil {
		return fmt.Errorf("revoke the sessions of user %s: %w", userID, err)
	}

	return nil
}

func (s *Session) RevokeOthers(ctx context.Context, userID uuid.UUID, keep string) error {
	if keep == "" {
		return s.RevokeAll(ctx, userID)
	}

	if err := s.repo.DeleteAllForUserExcept(ctx, spec.SessionDeletionExcept{UserID: userID, KeepToken: keep}); err != nil {
		return fmt.Errorf("revoke the other sessions of user %s: %w", userID, err)
	}

	return nil
}

func (s *Session) grantCookie(ctx context.Context, value string, remember bool) (*fiber.Cookie, error) {
	if remember {
		return s.Cookie(ctx, value)
	}

	return s.BrowserCookie(ctx, value)
}

func (s *Session) lifetime(ctx context.Context) time.Duration {
	days := s.settingsSvc.GetInt(ctx, config.SettingSessionDurationDays)
	if days < 1 {
		return defaultLifetime
	}

	return time.Duration(days) * sessionDay
}
