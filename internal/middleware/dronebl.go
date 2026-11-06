package middleware

import (
	"strings"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/session"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	blockedMessage = "your network is listed on a public abuse blocklist"

	blockedPage = `<!doctype html>
<html lang="en-GB">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<title>Access blocked</title>
<style>
:root { color-scheme: light dark; }
body {
  margin: 0;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1.5rem;
  box-sizing: border-box;
  font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  background: Canvas;
  color: CanvasText;
}
main {
  max-width: 32rem;
  padding: 2rem;
  border: 1px solid GrayText;
  border-radius: 0.5rem;
  text-align: center;
}
h1 { margin: 0 0 1rem; font-size: 1.5rem; }
p { margin: 0 0 1rem; line-height: 1.5; }
a.sign-in {
  display: inline-block;
  margin: 0.5rem 0 1rem;
  padding: 0.6rem 1.4rem;
  border: 1px solid currentColor;
  border-radius: 0.375rem;
  color: LinkText;
  text-decoration: none;
}
.muted { margin-bottom: 0; font-size: 0.875rem; color: GrayText; }
</style>
</head>
<body>
<main>
<h1>Access blocked</h1>
<p>Your connection comes from an address listed on a public abuse blocklist, so this site will not answer it.</p>
<p>This is usually not about you. Addresses are recycled, and whoever held yours before may have run an open proxy or a compromised machine.</p>
<a class="sign-in" href="/login">Sign in</a>
<p class="muted">If you have an account, you can still sign in. Otherwise, check whether your address is listed at dronebl.org/lookup, or reconnect to get a new one.</p>
</main>
</body>
</html>`
)

var (
	exemptFromDroneBL = map[string]bool{
		"/livez":  true,
		"/health": true,
	}

	loginEscapePaths = map[string]bool{
		"/login":                         true,
		"/login/verify":                  true,
		"/api/v1/auth/login":             true,
		"/api/v1/auth/two-factor/verify": true,
		"/api/v1/auth/session":           true,
		"/api/v1/site-info":              true,
	}
)

func RequireCleanIP(checker *dronebl.Checker, authSvc auth.Service, sessions *session.Manager) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		path := strings.ToLower(ctx.Path())
		if exemptFromDroneBL[path] {
			return ctx.Next()
		}

		if !checker.Enabled(ctx.Context()) {
			return ctx.Next()
		}

		ip, _ := ctx.Locals("client_ip").(string)
		if ip == "" {
			return ctx.Next()
		}

		allowed, err := checker.Allowlisted(ctx.Context(), ip, uuid.Nil)
		if err != nil {
			return err
		}
		if allowed {
			return ctx.Next()
		}

		verdict, blocked := checker.Blocked(ctx.Context(), ip)
		if !blocked {
			droneblChecks.WithLabelValues("clean").Inc()

			return ctx.Next()
		}

		signedIn, err := hasSession(ctx, authSvc, sessions)
		if err != nil {
			return err
		}

		if signedIn {
			droneblChecks.WithLabelValues("member").Inc()

			return ctx.Next()
		}

		if loginEscapePaths[path] || isStaticAsset(path) {
			droneblChecks.WithLabelValues("login_escape").Inc()

			return ctx.Next()
		}

		droneblChecks.WithLabelValues("blocked").Inc()
		recordBlockedClasses(verdict.Classes)
		logger.Ctx(ctx.Context()).Warn().
			Str("ip", anonymisedIP(ip)).
			Ints("classes", verdict.Classes).
			Str("path", path).
			Msg("dronebl blocked a request")

		return respondBlocked(ctx)
	}
}

func isStaticAsset(path string) bool {
	if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/uploads") {
		return false
	}

	return strings.Contains(strings.TrimPrefix(path, "/"), ".")
}

func respondBlocked(ctx fiber.Ctx) error {
	if !wantsHTML(ctx) {
		return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": blockedMessage,
		})
	}

	ctx.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)

	return ctx.Status(fiber.StatusForbidden).SendString(blockedPage)
}

func wantsHTML(ctx fiber.Ctx) bool {
	if strings.HasPrefix(strings.ToLower(ctx.Path()), "/api") {
		return false
	}

	return strings.Contains(ctx.Get(fiber.HeaderAccept), "text/html")
}
