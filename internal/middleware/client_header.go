package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

const (
	clientHeader = "X-FFM-Client"
)

func RequireClientHeader() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		switch ctx.Method() {
		case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
			return ctx.Next()
		}

		if !strings.HasPrefix(strings.ToLower(ctx.Path()), "/api/v1/") {
			return ctx.Next()
		}

		if ctx.Get(clientHeader) != "" {
			return ctx.Next()
		}

		return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "missing client header",
		})
	}
}
