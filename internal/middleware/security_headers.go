package middleware

import (
	"slices"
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

	unindexedPrefixes = []string{"/api/", "/uploads/"}
)

const (
	RobotsHeader         = "X-Robots-Tag"
	tdmReservationHeader = "tdm-reservation"
	noAIRobots           = "noai, noimageai"
	unindexedRobots      = "noindex, nofollow, noai, noimageai"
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
		header := &ctx.Response().Header
		header.Set(tdmReservationHeader, "1")
		header.Set(RobotsHeader, robotsFor(ctx.Path()))

		err := h(ctx)

		ctx.Response().Header.Del("Server")

		return err
	}
}

func robotsFor(path string) string {
	if slices.ContainsFunc(unindexedPrefixes, func(prefix string) bool { return strings.HasPrefix(path, prefix) }) {
		return unindexedRobots
	}

	return noAIRobots
}
