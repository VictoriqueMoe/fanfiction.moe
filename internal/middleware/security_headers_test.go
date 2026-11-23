package middleware

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSecurityHeaders_ReservesEveryResponseFromAI(t *testing.T) {
	tests := []struct {
		path       string
		wantRobots string
	}{
		{path: "/stories/abc", wantRobots: "noai, noimageai"},
		{path: "/api/v1/fanfics", wantRobots: "noindex, nofollow, noai, noimageai"},
		{path: "/uploads/covers/a.webp", wantRobots: "noindex, nofollow, noai, noimageai"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			// given
			app := fiber.New()
			app.Use(SecurityHeaders())
			app.Get("/*", func(ctx fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })

			// when
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, tt.path, nil))

			// then
			require.NoError(t, err)
			assert.Equal(t, "1", resp.Header.Get("tdm-reservation"))
			assert.Equal(t, tt.wantRobots, resp.Header.Get(RobotsHeader))
		})
	}
}

func securityHeadersOf(t *testing.T, app *fiber.App) http.Header {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	return resp.Header
}

func securityHeadersApp() *fiber.App {
	app := fiber.New()
	app.Use(SecurityHeaders())
	app.Get("/", func(ctx fiber.Ctx) error {
		return ctx.SendString("ok")
	})

	return app
}

func TestSecurityHeaders_EnforcesTheFullPolicy(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "scripts only come from known places", want: "script-src 'self' https://challenges.cloudflare.com 'nonce-"},
		{name: "everything else defaults to this site", want: "default-src 'self'"},
		{name: "the site cannot be framed", want: "frame-ancestors 'none'"},
		{name: "plugins stay off", want: "object-src 'none'"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			headers := securityHeadersOf(t, securityHeadersApp())

			// then
			assert.Contains(t, headers.Get(fiber.HeaderContentSecurityPolicy), tc.want)
		})
	}
}

func TestSecurityHeaders_NeverAllowsInlineScriptsWholesale(t *testing.T) {
	// when
	policy := securityHeadersOf(t, securityHeadersApp()).Get(fiber.HeaderContentSecurityPolicy)

	// then
	match := regexp.MustCompile(`script-src[^;]*`).FindString(policy)
	require.NotEmpty(t, match)
	assert.NotContains(t, match, "unsafe-inline")
	assert.NotContains(t, match, "unsafe-eval")
}

func TestSecurityHeaders_UsesAFreshNonceForEveryResponse(t *testing.T) {
	// given
	app := securityHeadersApp()
	nonce := regexp.MustCompile(`'nonce-([A-Za-z0-9+/=_-]+)'`)

	// when
	first := nonce.FindStringSubmatch(securityHeadersOf(t, app).Get(fiber.HeaderContentSecurityPolicy))
	second := nonce.FindStringSubmatch(securityHeadersOf(t, app).Get(fiber.HeaderContentSecurityPolicy))

	// then
	require.Len(t, first, 2)
	require.Len(t, second, 2)
	assert.NotEqual(t, first[1], second[1])
}

func TestSecurityHeaders_APageCanHideItself(t *testing.T) {
	// given
	app := fiber.New()
	app.Use(SecurityHeaders())
	app.Get("/*", func(ctx fiber.Ctx) error {
		ctx.Set(RobotsHeader, "noindex, nofollow, noai, noimageai")
		return ctx.SendStatus(fiber.StatusOK)
	})

	// when
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/stories/members-only", nil))

	// then
	require.NoError(t, err)
	assert.Equal(t, "noindex, nofollow, noai, noimageai", resp.Header.Get(RobotsHeader))
}

func TestOnlyVerifiedCrawlers_HidesTheRouteFromEveryoneElse(t *testing.T) {
	tests := []struct {
		name       string
		allowlist  string
		member     bool
		admin      bool
		wantStatus int
	}{
		{name: "a stranger", allowlist: "", wantStatus: fiber.StatusNotFound},
		{name: "a verified crawler", allowlist: "66.249.66.1", wantStatus: fiber.StatusOK},
		{name: "a signed-in admin", allowlist: "", member: true, admin: true, wantStatus: fiber.StatusOK},
		{name: "a signed-in member who is not staff", allowlist: "", member: true, wantStatus: fiber.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			cacheMgr := cache.NewManager(engines.NewInMemory(1 << 20))
			settingsSvc := settings.NewMockService(t)
			settingsSvc.EXPECT().Get(mock.Anything, config.SettingDroneBLAllowlist).Return(tt.allowlist)
			settingsSvc.EXPECT().Get(mock.Anything, mock.Anything).Return("").Maybe()
			settingsSvc.EXPECT().GetBool(mock.Anything, mock.Anything).Return(false).Maybe()
			userID := uuid.Nil
			authzSvc := authz.NewMockService(t)
			if tt.member {
				userID = uuid.New()
				authzSvc.EXPECT().Can(mock.Anything, userID, authz.PermViewAdminPanel).Return(tt.admin).Once()
			}
			checker := dronebl.New(settingsSvc, cacheMgr, nil, feed.New(settingsSvc, cacheMgr), authzSvc)
			app := fiber.New()
			app.Use(func(ctx fiber.Ctx) error {
				ctx.SetLocal("client_ip", "66.249.66.1")
				if userID != uuid.Nil {
					auth.Remember(ctx, &model.User{ID: userID}, nil)
				}
				return ctx.Next()
			})
			app.Get("/sitemap.xml", OnlyVerifiedCrawlers(checker), func(ctx fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })

			// when
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
