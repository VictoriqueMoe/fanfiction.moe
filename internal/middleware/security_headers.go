package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
)

var (
	cspDirectives = []string{
		"default-src 'self'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
		"object-src 'none'",
		"script-src 'self' https://challenges.cloudflare.com",
		"style-src 'self' 'unsafe-inline'",
		"font-src 'self'",
		"img-src 'self' data: blob: https:",
		"media-src 'self' blob: https:",
		"frame-src https://challenges.cloudflare.com https://www.youtube-nocookie.com",
		"connect-src 'self'",
	}

	contentSecurityPolicy = strings.Join(cspDirectives, "; ")
)

func SecurityHeaders() fiber.Handler {
	h := helmet.New(helmet.Config{
		XFrameOptions:             "DENY",
		ContentTypeNosniff:        "nosniff",
		ReferrerPolicy:            "strict-origin-when-cross-origin",
		ContentSecurityPolicy:     contentSecurityPolicy,
		PermissionPolicy:          "geolocation=(), camera=(), microphone=(), display-capture=()",
		CrossOriginEmbedderPolicy: "unsafe-none",
		CrossOriginOpenerPolicy:   "same-origin-allow-popups",
		CrossOriginResourcePolicy: "cross-origin",
		OriginAgentCluster:        "?1",
		XDNSPrefetchControl:       "off",
		XDownloadOptions:          "noopen",
		XPermittedCrossDomain:     "none",
		XSSProtection:             "0",
		HSTSMaxAge:                15552000,
		HSTSPreloadEnabled:        true,
	})

	return func(ctx fiber.Ctx) error {
		err := h(ctx)

		ctx.Response().Header.Del("Server")

		return err
	}
}
