package middleware

import (
	"context"
	"net/url"

	"fanfiction.moe/internal/config"
	appLogger "fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/hostauthorization"
)

func HostAuthorization(settingsSvc settings.Service) fiber.Handler {
	return hostauthorization.New(hostauthorization.Config{
		Next: func(ctx fiber.Ctx) bool {
			return ctx.Path() == "/health" ||
				ctx.Path() == "/livez"
		},
		AllowedHostsFunc: func(host string) bool {
			base := settingsSvc.Get(context.Background(), config.SettingBaseURL)

			parsed, err := url.Parse(base)
			if err != nil {
				return false
			}

			expected := parsed.Hostname()
			if expected == "" {
				return false
			}

			if host == expected {
				return true
			}

			return expected == "localhost" && (host == "127.0.0.1" || host == "::1")
		},
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			appLogger.Ctx(ctx.Context()).Err(err).
				Str("client_ip", ctx.IP()).
				Str("host", ctx.Hostname()).
				Str("method", ctx.Method()).
				Str("path", ctx.Path()).
				Msg("hostauthorization: rejected request")

			return ctx.SendStatus(fiber.StatusForbidden)
		},
	})
}
