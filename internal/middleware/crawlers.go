package middleware

import (
	"fanfiction.moe/internal/dronebl"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func OnlyVerifiedCrawlers(crawlers *dronebl.Checker) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		userID, _ := ctx.Locals("userID").(uuid.UUID)

		verified, err := crawlers.Allowlisted(ctx.Context(), clientIP(ctx), userID)
		if err != nil {
			return err
		}
		if !verified {
			return ctx.SendStatus(fiber.StatusNotFound)
		}

		return ctx.Next()
	}
}
