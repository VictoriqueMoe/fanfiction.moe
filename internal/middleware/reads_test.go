package middleware

import (
	"cmp"
	"context"
	"net/http"
	"net/http/httptest"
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

const (
	testReadsPerMinute   = 60
	testReadsPerDay      = 2000
	testReadsBeforeCheck = 300
	testReaderIP         = "203.0.113.7"
)

type (
	readsCase struct {
		turnstile bool
		allowlist string
		userID    uuid.UUID
		ip        string
		perMinute *int
	}
)

func newReadsApp(t *testing.T, tc readsCase) (*fiber.App, *cache.Manager) {
	t.Helper()

	cacheManager := cache.NewManager(engines.NewInMemory(1 << 20))
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetBool(mock.Anything, config.SettingTurnstileEnabled).Return(tc.turnstile).Maybe()
	perMinute := testReadsPerMinute
	if tc.perMinute != nil {
		perMinute = *tc.perMinute
	}
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingReadsPerMinute).Return(perMinute).Maybe()
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingReadsPerDay).Return(testReadsPerDay).Maybe()
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingReadsBeforeCheck).Return(testReadsBeforeCheck).Maybe()
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingDroneBLAllowlist).Return(tc.allowlist).Maybe()
	settingsSvc.EXPECT().Get(mock.Anything, mock.Anything).Return("").Maybe()

	authzSvc := authz.NewMockService(t)
	authzSvc.EXPECT().Can(mock.Anything, mock.Anything, authz.PermViewAdminPanel).Return(false).Maybe()

	limiter := NewRateLimiter(cacheManager, settingsSvc)
	crawlers := dronebl.New(settingsSvc, cacheManager, nil, feed.New(settingsSvc, cacheManager), authzSvc)

	app := fiber.New()
	app.Use(func(ctx fiber.Ctx) error {
		ctx.SetLocal("client_ip", cmp.Or(tc.ip, testReaderIP))
		if tc.userID != uuid.Nil {
			auth.Remember(ctx, &model.User{ID: tc.userID}, nil)
		}
		return ctx.Next()
	})
	app.Get("/read", limiter.LimitReads(crawlers), func(ctx fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })
	app.Post("/check", limiter.PassReadCheck())

	return app, cacheManager
}

func read(t *testing.T, app *fiber.App) *http.Response {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/read", nil))
	require.NoError(t, err)

	return resp
}

func useUp(t *testing.T, cacheManager *cache.Manager, namespace cache.Namespace, who string, limit int) {
	t.Helper()

	for range limit {
		_, err := cacheManager.Allow(context.Background(), namespace.Key(who), limit, namespace.TTL)
		require.NoError(t, err)
	}
}

func TestLimitReads_AsksForTheCheckPastItsLimitAndLetsTheReaderOnOncePassed(t *testing.T) {
	// given a reader who has read up to the check
	app, cacheManager := newReadsApp(t, readsCase{turnstile: true})
	useUp(t, cacheManager, cache.RateLimitReadCheck, "ip:"+testReaderIP, testReadsBeforeCheck)

	// when
	checked := read(t, app)
	passResp, err := app.Test(httptest.NewRequest(http.MethodPost, "/check", nil))
	require.NoError(t, err)
	afterPass := read(t, app)

	// then
	assert.Equal(t, fiber.StatusTooManyRequests, checked.StatusCode)
	assert.Equal(t, fiber.StatusNoContent, passResp.StatusCode)
	assert.Equal(t, fiber.StatusOK, afterPass.StatusCode)
}

func TestLimitReads_WithoutTurnstileOnlyTheHardLimitsApply(t *testing.T) {
	// given
	app, cacheManager := newReadsApp(t, readsCase{})
	useUp(t, cacheManager, cache.RateLimitReadCheck, "ip:"+testReaderIP, testReadsBeforeCheck)

	// when
	resp := read(t, app)

	// then
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestLimitReads_BlocksPastTheDailyLimitEvenAfterTheCheck(t *testing.T) {
	// given a reader who passed the check and then read the whole day's allowance
	app, cacheManager := newReadsApp(t, readsCase{turnstile: true})
	require.NoError(t, cacheManager.Set(context.Background(), cache.ReadCheckPassed.Key("ip:"+testReaderIP), true))
	useUp(t, cacheManager, cache.RateLimitReadDay, "ip:"+testReaderIP, testReadsPerDay)

	// when
	resp := read(t, app)

	// then
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get(fiber.HeaderRetryAfter))
}

func TestLimitReads_ALimitTurnedOffNeverRefuses(t *testing.T) {
	// given a reader who has used up the minute, with that limit turned off
	off := 0
	app, cacheManager := newReadsApp(t, readsCase{perMinute: &off})
	useUp(t, cacheManager, cache.RateLimitReadMinute, "ip:"+testReaderIP, testReadsPerMinute)

	// when
	resp := read(t, app)

	// then
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestLimitReads_CountsAnIPv6ReaderByTheirWholeNetwork(t *testing.T) {
	// given a /64 that used up its minute from another of its addresses
	app, cacheManager := newReadsApp(t, readsCase{ip: "2001:db8:1:1::abcd"})
	useUp(t, cacheManager, cache.RateLimitReadMinute, "ip:2001:db8:1:1::/64", testReadsPerMinute)

	// when
	resp := read(t, app)

	// then
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
}

func TestLimitReads_CountsASignedInReaderByAccountWhateverTheAddress(t *testing.T) {
	// given an account that used up its minute from other addresses
	userID := uuid.New()
	app, cacheManager := newReadsApp(t, readsCase{userID: userID})
	useUp(t, cacheManager, cache.RateLimitReadMinute, "user:"+userID.String(), testReadsPerMinute)

	// when
	resp := read(t, app)

	// then
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
}

func TestLimitReads_NeverLimitsAVerifiedCrawler(t *testing.T) {
	// given a crawler address with its minute already used up
	app, cacheManager := newReadsApp(t, readsCase{allowlist: testReaderIP})
	useUp(t, cacheManager, cache.RateLimitReadMinute, "ip:"+testReaderIP, testReadsPerMinute)

	// when
	resp := read(t, app)

	// then
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
