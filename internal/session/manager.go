package session

import (
	"context"
	"fmt"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/token"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	Disconnector interface {
		DisconnectUser(userID uuid.UUID) int
	}

	Manager struct {
		*cookie.Builder

		repo         repository.SessionRepository
		users        repository.UserRepository
		authz        authz.Service
		settingsSvc  settings.Service
		disconnector Disconnector
	}
)

const (
	cookieName        = "ffm_session"
	sessionDay        = 24 * time.Hour
	defaultDuration   = 30 * sessionDay
	TransientLifetime = 24 * time.Hour
)

func NewManager(repo repository.SessionRepository, users repository.UserRepository, authzSvc authz.Service, settingsSvc settings.Service) *Manager {
	m := &Manager{repo: repo, users: users, authz: authzSvc, settingsSvc: settingsSvc}
	m.Builder = cookie.NewBuilder(settingsSvc, cookieName, m.lifetime)

	return m
}

func (m *Manager) GetSelf(ctx context.Context, userID uuid.UUID) (*dto.SessionResponse, error) {
	user, err := m.users.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	granted := m.authz.EffectivePermissions(ctx, userID)
	permissions := make([]string, len(granted))
	for i, permission := range granted {
		permissions[i] = string(permission)
	}

	return &dto.SessionResponse{Authenticated: true, User: user.ToResponse(), Private: user.ToPrivateFields(), Permissions: permissions}, nil
}

func (m *Manager) Logout(ctx context.Context, presented string, userID uuid.UUID) error {
	if err := m.Delete(ctx, presented); err != nil {
		return err
	}

	if userID != uuid.Nil {
		m.Disconnect(userID)
	}

	return nil
}

func (m *Manager) SetDisconnector(d Disconnector) {
	m.disconnector = d
}

func (m *Manager) Disconnect(userID uuid.UUID) {
	if m.disconnector == nil {
		return
	}

	m.disconnector.DisconnectUser(userID)
}

func (m *Manager) Authenticate(ctx context.Context, presented string) (model.SessionAuthState, error) {
	state, err := m.repo.GetAuthState(ctx, presented)
	if err != nil {
		return model.SessionAuthState{}, fmt.Errorf("read session: %w", err)
	}

	if time.Now().After(state.ExpiresAt) {
		m.revoke(ctx, presented, state.UserID)

		return model.SessionAuthState{}, ErrSessionExpired
	}

	if state.Banned {
		m.revoke(ctx, presented, state.UserID)

		return state, ErrSessionBanned
	}

	return state, nil
}

func (m *Manager) revoke(ctx context.Context, presented string, userID uuid.UUID) {
	if err := m.repo.Delete(ctx, presented); err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("user_id", userID.String()).Msg("session not revoked")
	}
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

func (m *Manager) DeleteAllForUser(ctx context.Context, userID uuid.UUID) error {
	if err := m.repo.DeleteAllForUser(ctx, userID); err != nil {
		return err
	}

	m.Disconnect(userID)

	return nil
}

func (m *Manager) DeleteAllForUserExcept(ctx context.Context, s spec.SessionDeletionExcept) error {
	if s.KeepToken == "" {
		return m.DeleteAllForUser(ctx, s.UserID)
	}

	if err := m.repo.DeleteAllForUserExcept(ctx, s); err != nil {
		return err
	}

	m.Disconnect(s.UserID)

	return nil
}

func (m *Manager) lifetime(ctx context.Context) time.Duration {
	days := m.settingsSvc.GetInt(ctx, config.SettingSessionDurationDays)
	if days < 1 {
		return defaultDuration
	}

	return time.Duration(days) * sessionDay
}
