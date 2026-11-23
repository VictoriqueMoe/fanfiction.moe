package middleware

import (
	"fanfiction.moe/internal/dronebl"

	"github.com/gofiber/fiber/v3"
)

func OnlyVerifiedCrawlers(crawlers *dronebl.Checker) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		verified, err := crawlers.Allowlisted(ctx.Context(), clientIP(ctx), signedInID(ctx))
		if err != nil {
			return err
		}
		if !verified {
			return ctx.SendStatus(fiber.StatusNotFound)
		}

		return ctx.Next()
	}
}
