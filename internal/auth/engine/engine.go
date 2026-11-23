package engine

import (
	"context"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type (
	Engine interface {
		Name() string
		Token(c fiber.Ctx) (string, error)
		User(ctx context.Context, token string) (*model.User, error)
		Grant(c fiber.Ctx, grant spec.LoginGrant) error
		Clear(c fiber.Ctx) error
		Revoke(ctx context.Context, token string) error
		RevokeAll(ctx context.Context, userID uuid.UUID) error
		RevokeOthers(ctx context.Context, userID uuid.UUID, keep string) error
	}

	Credential struct {
		Engine string
		Token  string
	}
)
