package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func cacheHeaderApp(t *testing.T, status int) *fiber.App {
	t.Helper()

	app := fiber.New()
	app.Use(CacheHeaders())
	app.All("/*", func(ctx fiber.Ctx) error {
		return ctx.SendStatus(status)
	})

	return app
}

func cacheControlFor(t *testing.T, app *fiber.App, path string) string {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest("GET", path, nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	return resp.Header.Get("Cache-Control")
}

func TestCacheHeaders_NeverLetsAnErrorIntoASharedCache(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		status int
	}{
		{name: "private mode refusing an upload", path: "/uploads/covers/a_1.webp", status: fiber.StatusUnauthorized},
		{name: "dronebl refusing an upload", path: "/uploads/covers/a_1.webp", status: fiber.StatusForbidden},
		{name: "a missing upload", path: "/uploads/covers/gone.webp", status: fiber.StatusNotFound},
		{name: "an og image refusal", path: "/og-image/covers/a_1.jpg", status: fiber.StatusUnauthorized},
		{name: "a hashed asset refusal", path: "/assets/index-a1b2c3.js", status: fiber.StatusForbidden},
		{name: "an api refusal", path: "/api/v1/works", status: fiber.StatusUnauthorized},
		{name: "an origin error", path: "/uploads/covers/a_1.webp", status: fiber.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given a path whose success response is cacheable
			app := cacheHeaderApp(t, tc.status)

			// when the request is refused instead
			got := cacheControlFor(t, app, tc.path)

			// then cloudflare must never store one caller's rejection and serve it to everyone
			assert.NotContains(t, got, "public")
			assert.Contains(t, got, "no-store")
		})
	}
}

func TestCacheHeaders_KeepsMediaOutOfTheSharedCache(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "uploaded media", path: "/uploads/covers/a_1.webp"},
		{name: "the og image mirror", path: "/og-image/covers/a_1.jpg"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given media that may belong to a registered-only or mature work
			app := cacheHeaderApp(t, fiber.StatusOK)

			// when a reader fetches one successfully
			got := cacheControlFor(t, app, tc.path)

			// then the edge must not keep a copy to hand to logged out strangers
			assert.NotContains(t, got, "public")
			assert.Equal(t, "private, max-age=2592000", got)
		})
	}
}

func TestCacheHeaders_LeavesHashedAssetsImmutable(t *testing.T) {
	// given
	app := cacheHeaderApp(t, fiber.StatusOK)

	// when
	got := cacheControlFor(t, app, "/assets/index-a1b2c3.js")

	// then content hashed bundles are the same bytes for everyone
	assert.True(t, strings.Contains(got, "public") && strings.Contains(got, "immutable"), "got %q", got)
}
