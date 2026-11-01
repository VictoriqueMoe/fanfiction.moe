package utils

import (
	"crypto/sha256"
	"fmt"

	"fanfiction.moe/internal/bounds"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func Page(ctx fiber.Ctx, defaultLimit int) bounds.Page {
	return bounds.NewPage(fiber.Query[int](ctx, "limit", defaultLimit), fiber.Query[int](ctx, "offset", 0))
}

func ParseIDParam(ctx fiber.Ctx, param string) (uuid.UUID, bool) {
	id, err := uuid.Parse(ctx.Params(param))
	if err != nil {
		_ = BadRequest(ctx, "invalid "+param)
		return uuid.Nil, false
	}
	return id, true
}

func ParseID(ctx fiber.Ctx) (uuid.UUID, bool) {
	return ParseIDParam(ctx, "id")
}

func UserID(ctx fiber.Ctx) uuid.UUID {
	id, _ := ctx.Locals("userID").(uuid.UUID)
	return id
}

func OptionalUserID(ctx fiber.Ctx) (uuid.UUID, bool) {
	id, ok := ctx.Locals("userID").(uuid.UUID)
	return id, ok
}

func ActorAndTarget(ctx fiber.Ctx) (uuid.UUID, uuid.UUID, bool) {
	targetID, ok := ParseID(ctx)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	return UserID(ctx), targetID, true
}

func ViewerHash(ctx fiber.Ctx) string {
	userID, ok := OptionalUserID(ctx)

	var raw string
	if ok && userID != uuid.Nil {
		raw = userID.String()
	} else {
		raw = ctx.IP()
	}

	h := sha256.Sum256([]byte(raw))
	return fmt.Sprintf("%x", h[:16])
}
