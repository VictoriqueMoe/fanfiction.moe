package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

func CacheHeaders() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		path := ctx.Path()
		if err := ctx.Next(); err != nil {
			return err
		}

		if ctx.Response().StatusCode() >= 400 {
			ctx.Set("Cache-Control", "private, no-store")

			return nil
		}

		switch {
		case strings.HasPrefix(path, "/static/assets/") || strings.HasPrefix(path, "/assets/"):
			ctx.Set("Cache-Control", "public, max-age=31536000, immutable")
		case strings.HasPrefix(path, "/uploads/") || strings.HasPrefix(path, "/og-image/"):
			ctx.Set("Cache-Control", "private, max-age=2592000")
		case strings.HasPrefix(path, "/favicon/"):
			ctx.Set("Cache-Control", "public, max-age=2592000")
		case strings.HasPrefix(path, "/api"):
			ctx.Set("Cache-Control", "no-cache, must-revalidate")
		default:
			ctx.Set("Cache-Control", "no-cache, no-store, must-revalidate")
			ctx.Set("Pragma", "no-cache")
			ctx.Set("Expires", "0")
		}

		return nil
	}
}
