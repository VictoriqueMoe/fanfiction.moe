package middleware

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"fanfiction.moe/internal/auth"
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

type (
	droneblCase struct {
		enabled   bool
		listed    bool
		allowlist string
		ignored   string
	}
)

func droneblApp(t *testing.T, tc droneblCase, authSvc auth.Service) *fiber.App {
	t.Helper()

	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetBool(mock.Anything, config.SettingDroneBLEnabled).Return(tc.enabled).Maybe()
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingDroneBLAllowlist).Return(tc.allowlist).Maybe()
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingDroneBLIgnoredClasses).Return(tc.ignored).Maybe()

	resolver := dronebl.NewMockResolver(t)
	if tc.listed {
		resolver.EXPECT().
			LookupNetIP(mock.Anything, "ip4", mock.Anything).
			Return([]netip.Addr{netip.AddrFrom4([4]byte{127, 0, 0, 13})}, nil).
			Maybe()
	} else {
		resolver.EXPECT().
			LookupNetIP(mock.Anything, "ip4", mock.Anything).
			Return(nil, &net.DNSError{Err: "no such host", IsNotFound: true}).
			Maybe()
	}

	cacheMgr := cache.NewManager(engines.NewInMemory(0))
	checker := dronebl.New(settingsSvc, cacheMgr, resolver, feed.New(settingsSvc, cacheMgr), authz.NewMockService(t))

	app := fiber.New()
	app.Use(func(ctx fiber.Ctx) error {
		ctx.SetLocal("client_ip", "190.114.41.165")

		return ctx.Next()
	})
	app.Use(RequireCleanIP(checker, authSvc, newTestSessions(t, settingsSvc)))
	app.All("/*", func(ctx fiber.Ctx) error {
		return ctx.SendString("handler reached")
	})

	return app
}

func getAs(t *testing.T, app *fiber.App, path, accept, token string) (int, string) {
	t.Helper()

	req := httptest.NewRequest("GET", path, nil)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if token != "" {
		req.AddCookie(&http.Cookie{Name: testCookieName, Value: token})
	}

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	return resp.StatusCode, resp.Header.Get("Content-Type")
}

func TestRequireCleanIP_BlocksAListedAddress(t *testing.T) {
	// given a listed visitor with no session
	app := droneblApp(t, droneblCase{enabled: true, listed: true}, auth.NewMockService(t))

	// when they ask for a page
	status, contentType := getAs(t, app, "/browse", "text/html", "")

	// then they get the blocked page, not the site
	assert.Equal(t, fiber.StatusForbidden, status)
	assert.Contains(t, contentType, "text/html")
}

func TestRequireCleanIP_AnswersAPICallsWithJSON(t *testing.T) {
	// given the same visitor, but the request is from the app rather than a navigation
	app := droneblApp(t, droneblCase{enabled: true, listed: true}, auth.NewMockService(t))

	// when
	status, contentType := getAs(t, app, "/api/v1/stories", "text/html", "")

	// then an API caller must never be handed an HTML page to parse
	assert.Equal(t, fiber.StatusForbidden, status)
	assert.Contains(t, contentType, "application/json")
}

func TestRequireCleanIP_LetsASignedInMemberThrough(t *testing.T) {
	// given a member whose address happens to be listed
	authSvc := auth.NewMockService(t)
	authSvc.EXPECT().Authenticate(mock.Anything, testToken).Return(liveState(uuid.New()), nil).Once()
	app := droneblApp(t, droneblCase{enabled: true, listed: true}, authSvc)

	// when
	status, _ := getAs(t, app, "/browse", "text/html", testToken)

	// then the session vouches for them
	assert.Equal(t, fiber.StatusOK, status)
}

func TestRequireCleanIP_LetsACleanAddressThrough(t *testing.T) {
	// given
	app := droneblApp(t, droneblCase{enabled: true, listed: false}, auth.NewMockService(t))

	// when
	status, _ := getAs(t, app, "/browse", "text/html", "")

	// then
	assert.Equal(t, fiber.StatusOK, status)
}

func TestRequireCleanIP_DoesNothingWhileDisabled(t *testing.T) {
	// given the setting is off, which is the default
	app := droneblApp(t, droneblCase{enabled: false, listed: true}, auth.NewMockService(t))

	// when
	status, _ := getAs(t, app, "/browse", "text/html", "")

	// then the blocklist is never consulted
	assert.Equal(t, fiber.StatusOK, status)
}

func TestRequireCleanIP_HonoursTheAllowlist(t *testing.T) {
	// given an operator who rescued their own range
	app := droneblApp(t, droneblCase{enabled: true, listed: true, allowlist: "190.114.41.0/24"}, auth.NewMockService(t))

	// when
	status, _ := getAs(t, app, "/browse", "text/html", "")

	// then
	assert.Equal(t, fiber.StatusOK, status)
}

func TestRequireCleanIP_HonoursIgnoredClasses(t *testing.T) {
	// given class 13, the noisy one that catches recycled residential addresses
	app := droneblApp(t, droneblCase{enabled: true, listed: true, ignored: "13"}, auth.NewMockService(t))

	// when
	status, _ := getAs(t, app, "/browse", "text/html", "")

	// then
	assert.Equal(t, fiber.StatusOK, status)
}

func TestRequireCleanIP_LeavesAnEscapeRouteToSignIn(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "the login page itself", path: "/login"},
		{name: "the login endpoint", path: "/api/v1/auth/login"},
		{name: "the second-factor page", path: "/login/verify"},
		{name: "the second-factor endpoint", path: "/api/v1/auth/two-factor/verify"},
		{name: "the session endpoint", path: "/api/v1/auth/session"},
		{name: "site info, which the shell needs to boot", path: "/api/v1/site-info"},
		{name: "a javascript bundle", path: "/assets/index-a1b2c3.js"},
		{name: "a stylesheet", path: "/assets/index-a1b2c3.css"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given a listed member whose session has expired
			app := droneblApp(t, droneblCase{enabled: true, listed: true}, auth.NewMockService(t))

			// when
			status, _ := getAs(t, app, tc.path, "text/html", "")

			// then they can still reach the login page and sign back in
			assert.Equal(t, fiber.StatusOK, status)
		})
	}
}

func TestRequireCleanIP_StillBlocksTheThingsWorthBlocking(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "registration, which is how a raid starts", path: "/api/v1/auth/register"},
		{name: "uploaded media, which is the bandwidth", path: "/uploads/covers/a_1.webp"},
		{name: "an ordinary api call", path: "/api/v1/stories"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			app := droneblApp(t, droneblCase{enabled: true, listed: true}, auth.NewMockService(t))

			// when
			status, _ := getAs(t, app, tc.path, "text/html", "")

			// then
			assert.Equal(t, fiber.StatusForbidden, status)
		})
	}
}

func TestRequireCleanIP_NeverBlocksTheHealthcheck(t *testing.T) {
	tests := []string{"/livez", "/health"}

	for _, path := range tests {
		t.Run(path, func(t *testing.T) {
			// given a listed address, which the compose healthcheck could well be
			app := droneblApp(t, droneblCase{enabled: true, listed: true}, auth.NewMockService(t))

			// when
			status, _ := getAs(t, app, path, "", "")

			// then a blocked healthcheck would take the container down
			assert.Equal(t, fiber.StatusOK, status)
		})
	}
}

func TestRequireCleanIP_SkipsWhenTheAddressIsUnknown(t *testing.T) {
	// given a request that never got a client_ip local
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetBool(mock.Anything, config.SettingDroneBLEnabled).Return(true).Maybe()
	cacheMgr := cache.NewManager(engines.NewInMemory(0))
	checker := dronebl.New(settingsSvc, cacheMgr, dronebl.NewMockResolver(t), feed.New(settingsSvc, cacheMgr), authz.NewMockService(t))

	app := fiber.New()
	app.Use(RequireCleanIP(checker, auth.NewMockService(t), newTestSessions(t, settingsSvc)))
	app.Get("/*", func(ctx fiber.Ctx) error {
		return ctx.SendString("handler reached")
	})

	// when
	status, _ := getAs(t, app, "/browse", "text/html", "")

	// then no resolver expectation was registered, so a lookup would fail the test
	assert.Equal(t, fiber.StatusOK, status)
}
