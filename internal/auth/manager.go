package auth

import (
	"context"

	"fanfiction.moe/internal/auth/engine"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	Disconnector interface {
		DisconnectUser(userID uuid.UUID) int
	}

	Manager struct {
		factory      *Factory
		disconnector Disconnector
	}
)

func NewManager(factory *Factory, disconnector Disconnector) *Manager {
	return &Manager{factory: factory, disconnector: disconnector}
}

func (m *Manager) Credential(c fiber.Ctx) (engine.Credential, error) {
	for _, candidate := range m.factory.Engines() {
		presented, err := candidate.Token(c)
		if err != nil {
			return engine.Credential{}, err
		}

		if presented != "" {
			return engine.Credential{Engine: candidate.Name(), Token: presented}, nil
		}
	}

	return engine.Credential{}, nil
}

func (m *Manager) User(ctx context.Context, credential engine.Credential) (*model.User, error) {
	carrier, err := m.factory.Engine(credential.Engine)
	if err != nil {
		return nil, err
	}

	return carrier.User(ctx, credential.Token)
}

func (m *Manager) Grant(c fiber.Ctx, grant spec.LoginGrant) error {
	issuer := m.factory.Issuer()

	return issuer.Grant(c, grant)
}

func (m *Manager) Revoke(ctx context.Context, credential engine.Credential) error {
	carrier, err := m.factory.Engine(credential.Engine)
	if err != nil {
		return err
	}

	return carrier.Revoke(ctx, credential.Token)
}

func (m *Manager) Clear(c fiber.Ctx) error {
	for _, candidate := range m.factory.Engines() {
		if err := candidate.Clear(c); err != nil {
			return err
		}
	}

	return nil
}

func (m *Manager) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	for _, candidate := range m.factory.Engines() {
		if err := candidate.RevokeAll(ctx, userID); err != nil {
			return err
		}
	}

	m.Disconnect(userID)

	return nil
}

func (m *Manager) RevokeOthers(ctx context.Context, userID uuid.UUID, keep engine.Credential) error {
	for _, candidate := range m.factory.Engines() {
		kept := ""
		if candidate.Name() == keep.Engine {
			kept = keep.Token
		}

		if err := candidate.RevokeOthers(ctx, userID, kept); err != nil {
			return err
		}
	}

	m.Disconnect(userID)

	return nil
}

func (m *Manager) Disconnect(userID uuid.UUID) {
	m.disconnector.DisconnectUser(userID)
}
