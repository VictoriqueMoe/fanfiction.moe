package middleware

import (
	"strings"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
)

var (
	maintenanceAllowed = map[string]bool{
		"/api/v1/site-info":              true,
		"/api/v1/auth/login":             true,
		"/api/v1/auth/two-factor/verify": true,
		"/api/v1/auth/session":           true,
	}
)

func maintenanceMiddleware(settingsSvc settings.Service, sessions *session.Manager, authn auth.Service, authzSvc authz.Service) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if !settingsSvc.GetBool(ctx.Context(), config.SettingMaintenanceMode) {
			return ctx.Next()
		}

		path := strings.ToLower(ctx.Path())

		if !strings.HasPrefix(path, "/api") {
			return ctx.Next()
		}

		if maintenanceAllowed[path] {
			return ctx.Next()
		}

		token, err := sessions.Token(ctx)
		if err != nil {
			return err
		}

		if token != "" {
			if user, err := authenticate(ctx, authn, token); err == nil {
				if authzSvc.Can(ctx.Context(), user.ID, authz.PermManageSettings) {
					return ctx.Next()
				}
			}
		}

		return ctx.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "site is under maintenance",
		})
	}
}
