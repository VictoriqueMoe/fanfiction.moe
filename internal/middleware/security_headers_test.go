package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/dronebl/feed"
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
				ctx.SetLocal("userID", userID)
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
