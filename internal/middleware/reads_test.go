package middleware

import (
	"cmp"
	"context"
	"encoding/json"
	"io"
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
	"fanfiction.moe/internal/token"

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

	storyPage    = "story meta"
	withheldPage = "meta withheld"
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
	app.Get("/page", limiter.MeterStoryPages(crawlers), func(ctx fiber.Ctx) error {
		if StoryMetaWithheld(ctx) {
			return ctx.SendString(withheldPage)
		}

		return ctx.SendString(storyPage)
	})
	app.Get("/comments", limiter.LimitComments(crawlers), func(ctx fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })
	app.Post("/check", limiter.PassReadCheck())

	return app, cacheManager
}

func readComments(t *testing.T, app *fiber.App) *http.Response {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/comments", nil))
	require.NoError(t, err)

	return resp
}

func read(t *testing.T, app *fiber.App, cookies ...*http.Cookie) *http.Response {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/read", nil)
	for _, presented := range cookies {
		req.AddCookie(presented)
	}

	resp, err := app.Test(req)
	require.NoError(t, err)

	return resp
}

func passCheck(t *testing.T, app *fiber.App) *http.Cookie {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/check", nil))
	require.NoError(t, err)
	require.Equal(t, fiber.StatusNoContent, resp.StatusCode)

	issued := resp.Cookies()
	require.Len(t, issued, 1)

	return issued[0]
}

func refusalCode(t *testing.T, resp *http.Response) string {
	t.Helper()

	var body struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	return body.Code
}

func openPage(t *testing.T, app *fiber.App) string {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/page", nil))
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return string(body)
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
	pass := passCheck(t, app)
	afterPass := read(t, app, pass)

	// then
	assert.Equal(t, fiber.StatusTooManyRequests, checked.StatusCode)
	assert.Equal(t, readCheckCode, refusalCode(t, checked))
	assert.Equal(t, fiber.StatusOK, afterPass.StatusCode)
}

func TestLimitReads_AsksAgainOnceThePassHasCoveredItsReads(t *testing.T) {
	app, cacheManager := newReadsApp(t, readsCase{turnstile: true})
	useUp(t, cacheManager, cache.RateLimitReadCheck, "ip:"+testReaderIP, testReadsBeforeCheck)
	pass := passCheck(t, app)
	useUp(t, cacheManager, cache.RateLimitReadPass, token.Hash(pass.Value), testReadsBeforeCheck)

	resp := read(t, app, pass)

	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
	assert.Equal(t, readCheckCode, refusalCode(t, resp))
}

func TestLimitReads_APassOnlyCountsForTheBrowserThatEarnedIt(t *testing.T) {
	app, cacheManager := newReadsApp(t, readsCase{turnstile: true})
	useUp(t, cacheManager, cache.RateLimitReadCheck, "ip:"+testReaderIP, testReadsBeforeCheck)
	passCheck(t, app)

	resp := read(t, app)

	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
	assert.Equal(t, readCheckCode, refusalCode(t, resp))
}

func TestPassReadCheck_IssuesNoPassWhileTheCheckIsOff(t *testing.T) {
	app, _ := newReadsApp(t, readsCase{})

	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/check", nil))
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	assert.Empty(t, resp.Cookies())
}

func TestLimitReads_IgnoresAPassTheSiteNeverIssued(t *testing.T) {
	app, cacheManager := newReadsApp(t, readsCase{turnstile: true})
	useUp(t, cacheManager, cache.RateLimitReadCheck, "ip:"+testReaderIP, testReadsBeforeCheck)

	resp := read(t, app, &http.Cookie{Name: readCheckCookieName, Value: "made-up"})

	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
	assert.Equal(t, readCheckCode, refusalCode(t, resp))
}

func TestMeterStoryPages_CountsEachPageAsARead(t *testing.T) {
	one := 1
	app, _ := newReadsApp(t, readsCase{perMinute: &one})

	first := openPage(t, app)
	second := openPage(t, app)

	assert.Equal(t, storyPage, first)
	assert.Equal(t, withheldPage, second)
}

func TestMeterStoryPages_PagesAndReadsHaveSeparateAllowances(t *testing.T) {
	one := 1
	app, _ := newReadsApp(t, readsCase{perMinute: &one})

	page := openPage(t, app)
	reading := read(t, app)

	assert.Equal(t, storyPage, page)
	assert.Equal(t, fiber.StatusOK, reading.StatusCode)
}

func TestLimitComments_RefusesPastItsOwnAllowanceAndLeavesReadingAlone(t *testing.T) {
	one := 1
	app, _ := newReadsApp(t, readsCase{perMinute: &one})

	first := readComments(t, app)
	second := readComments(t, app)
	reading := read(t, app)

	assert.Equal(t, fiber.StatusOK, first.StatusCode)
	assert.Equal(t, fiber.StatusTooManyRequests, second.StatusCode)
	assert.NotEmpty(t, second.Header.Get(fiber.HeaderRetryAfter))
	assert.Equal(t, fiber.StatusOK, reading.StatusCode)
}

func TestLimitComments_ReadingDoesNotUseUpTheCommentAllowance(t *testing.T) {
	app, cacheManager := newReadsApp(t, readsCase{})
	useUp(t, cacheManager, cache.RateLimitReadMinute, "ip:"+testReaderIP, testReadsPerMinute)

	resp := readComments(t, app)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestMeterStoryPages_NeverWithholdsFromAVerifiedCrawler(t *testing.T) {
	app, cacheManager := newReadsApp(t, readsCase{allowlist: testReaderIP})
	useUp(t, cacheManager, cache.RateLimitPageMinute, "ip:"+testReaderIP, testReadsPerMinute)

	got := openPage(t, app)

	assert.Equal(t, storyPage, got)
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
	pass := passCheck(t, app)
	useUp(t, cacheManager, cache.RateLimitReadDay, "ip:"+testReaderIP, testReadsPerDay)

	// when
	resp := read(t, app, pass)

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
