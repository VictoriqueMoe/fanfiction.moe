package utils

import (
	"slices"
	"strings"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/model/spec"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func Page(ctx fiber.Ctx, defaultLimit int) bounds.Page {
	return bounds.NewPage(fiber.Query[int](ctx, "limit", defaultLimit), fiber.Query[int](ctx, "offset", 0))
}

func SearchTerm(ctx fiber.Ctx) string {
	return strings.TrimSpace(ctx.Query("search"))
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
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return uuid.Nil
	}

	return user.ID
}

func Username(ctx fiber.Ctx) string {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return ""
	}

	return user.Username
}

func Reader(ctx fiber.Ctx) spec.Reader {
	if user, ok := auth.CurrentUser(ctx); ok {
		return spec.Reader{ID: user.ID, HidesMature: user.HideMature, Languages: user.StoryLanguages}
	}

	languages := []string{}
	for part := range strings.SplitSeq(ctx.Get(middleware.LanguagesHeader), ",") {
		code := strings.TrimSpace(part)
		if code != "" && !slices.Contains(languages, code) {
			languages = append(languages, code)
		}
	}

	return spec.Reader{Languages: languages}
}

func OptionalUserID(ctx fiber.Ctx) (uuid.UUID, bool) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return uuid.Nil, false
	}

	return user.ID, true
}

func ActorAndTarget(ctx fiber.Ctx) (uuid.UUID, uuid.UUID, bool) {
	targetID, ok := ParseID(ctx)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	return UserID(ctx), targetID, true
}

func ViewerIdentity(ctx fiber.Ctx) string {
	userID, ok := OptionalUserID(ctx)
	if ok && userID != uuid.Nil {
		return "user:" + userID.String()
	}

	return "ip:" + ctx.IP()
}

func OptionalUUIDQuery(ctx fiber.Ctx, key string) (*uuid.UUID, bool) {
	raw := ctx.Query(key)
	if raw == "" {
		return nil, true
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		_ = BadRequest(ctx, "invalid "+key)
		return nil, false
	}

	return &id, true
}

func UUIDListQuery(ctx fiber.Ctx, key string, max int) ([]uuid.UUID, bool) {
	raw := strings.TrimSpace(ctx.Query(key))
	if raw == "" {
		return nil, true
	}

	parts := strings.Split(raw, ",")
	if len(parts) > max {
		_ = BadRequest(ctx, "too many values for "+key)
		return nil, false
	}

	ids := make([]uuid.UUID, 0, len(parts))
	for _, part := range parts {
		id, err := uuid.Parse(strings.TrimSpace(part))
		if err != nil {
			_ = BadRequest(ctx, "invalid "+key)
			return nil, false
		}

		ids = append(ids, id)
	}

	return ids, true
}
