package middleware

import (
	"context"
	"fmt"
	"net/netip"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl"
	appLogger "fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/etag"
	fiberRecover "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/rs/zerolog"
)

type (
	BodyLimitListener struct {
		app *fiber.App
	}
)

const (
	slowRequestThreshold = 250 * time.Millisecond
	loggedIPv4PrefixBits = 24
	loggedIPv6PrefixBits = 48
)

var (
	redactedQueryKeys = map[string]bool{
		"token":        true,
		"access_token": true,
		"session":      true,
		"key":          true,
		"secret":       true,
		"password":     true,
	}
)

func Setup(app *fiber.App, settingsSvc settings.Service, sessions *session.Manager, authn auth.Service, authzSvc authz.Service, droneblChecker *dronebl.Checker) {
	app.Server().MaxRequestBodySize = settingsSvc.GetInt(context.Background(), config.SettingMaxBodySize)

	app.Use(fiberRecover.New(fiberRecover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(ctx fiber.Ctx, e any) {
			appLogger.Ctx(ctx.Context()).Error().
				Err(fmt.Errorf("panic: %v", e)).
				Str("method", ctx.Method()).
				Str("path", ctx.Path()).
				Str("stack", string(debug.Stack())).
				Msg("recovered from panic in request handler")
		},
	}))

	app.Use(Tracing())
	app.Use(LimitBodies(settingsSvc))
	app.Use(HostAuthorization(settingsSvc))
	app.Use(SecurityHeaders())
	app.Use(etag.New(etag.Config{Next: isStreamedPath}))

	app.Use(CacheHeaders())

	app.Use(cors.New(cors.Config{
		AllowCredentials: true,
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", clientHeader, LanguagesHeader},
		AllowOriginsFunc: func(origin string) bool {
			return origin == settingsSvc.Get(context.Background(), config.SettingBaseURL)
		},
	}))

	app.Use(RejectForeignOrigins(settingsSvc))
	app.Use(RejectPlainTextBodies())
	app.Use(RequireClientHeader())

	app.Use(func(ctx fiber.Ctx) error {
		ip := ctx.IP()
		if ip == "" {
			if addr := ctx.RequestCtx().RemoteAddr(); addr != nil {
				ip = addr.String()
			}
		}
		ctx.SetLocal("client_ip", ip)
		return ctx.Next()
	})

	app.Use(RequireCleanIP(droneblChecker, sessions, authn))

	app.Use(func(ctx fiber.Ctx) error {
		start := time.Now()

		err := ctx.Next()

		latency := time.Since(start)
		slow := latency >= slowRequestThreshold && !isStreamedPath(ctx)
		if !slow && shouldSkipRequestLog(ctx) {
			return err
		}

		status := ctx.Response().StatusCode()
		ip, _ := ctx.Locals("client_ip").(string)

		reqLogger := appLogger.Ctx(ctx.Context())

		event := reqLogger.WithLevel(requestLogLevel(status, slow))
		if slow {
			event = event.Bool("slow", true)
		}

		query := redactedQueryString(ctx)
		pathWithQuery := ctx.Path()
		if query != "" {
			pathWithQuery += "?" + query
		}

		event.Msgf("| %d | %14s | %s | %s %s", status, latency, anonymisedIP(ip), ctx.Method(), pathWithQuery)
		return err
	})

	app.Use(maintenanceMiddleware(settingsSvc, sessions, authn, authzSvc))
}

func anonymisedIP(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return "unknown"
	}

	bits := loggedIPv6PrefixBits
	if addr.Unmap().Is4() {
		addr = addr.Unmap()
		bits = loggedIPv4PrefixBits
	}

	prefix, err := addr.Prefix(bits)
	if err != nil {
		return "unknown"
	}

	return prefix.String()
}

func redactedQueryString(ctx fiber.Ctx) string {
	var b strings.Builder
	for key, value := range ctx.RequestCtx().QueryArgs().All() {
		if b.Len() > 0 {
			b.WriteByte('&')
		}

		b.Write(key)
		b.WriteByte('=')
		if redactedQueryKeys[strings.ToLower(string(key))] {
			b.WriteString("<redacted>")
			continue
		}

		b.Write(value)
	}

	return b.String()
}

func isStreamedPath(ctx fiber.Ctx) bool {
	path := ctx.Path()

	return strings.HasPrefix(path, "/uploads/") ||
		strings.HasPrefix(path, "/og-image/") ||
		path == "/api/v1/me/backup" ||
		(strings.HasPrefix(path, "/api/v1/fanfics/") && strings.HasSuffix(path, "/download"))
}

func requestLogLevel(status int, slow bool) zerolog.Level {
	switch {
	case status >= 500:
		return zerolog.ErrorLevel
	case status >= 400 || slow:
		return zerolog.WarnLevel
	default:
		return zerolog.InfoLevel
	}
}

func shouldSkipRequestLog(ctx fiber.Ctx) bool {
	if zerolog.GlobalLevel() <= zerolog.DebugLevel {
		return false
	}
	path := ctx.Path()
	if strings.HasPrefix(path, "/uploads/") ||
		strings.HasPrefix(path, "/static/assets/") ||
		strings.HasPrefix(path, "/assets/") ||
		strings.HasPrefix(path, "/favicon") {
		return true
	}
	return ctx.Method() == "GET" && ctx.Response().StatusCode() < 400
}

func NewBodyLimitListener(app *fiber.App) *BodyLimitListener {
	return &BodyLimitListener{app: app}
}

func (l *BodyLimitListener) OnSettingChanged(key config.SiteSettingKey, value string) {
	if key != config.SettingMaxBodySize.Key {
		return
	}

	size, err := strconv.Atoi(value)
	if err != nil || size <= 0 {
		return
	}

	l.app.Server().MaxRequestBodySize = size
}
