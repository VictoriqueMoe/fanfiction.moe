package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newReadBudgetApp(t *testing.T, turnstile bool) (*fiber.App, *cache.Manager) {
	t.Helper()

	cacheManager := cache.NewManager(engines.NewInMemory(1 << 20))
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetBool(mock.Anything, config.SettingTurnstileEnabled).Return(turnstile).Maybe()
	settingsSvc.EXPECT().GetBool(mock.Anything, mock.Anything).Return(false).Maybe()
	settingsSvc.EXPECT().Get(mock.Anything, mock.Anything).Return("").Maybe()

	budget := NewReadBudget(cacheManager, settingsSvc, dronebl.New(settingsSvc, cacheManager, nil, feed.New(settingsSvc, cacheManager)))

	app := fiber.New()
	app.Get("/read", budget.Reads(), func(ctx fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })
	app.Post("/clear", budget.Clear())

	return app, cacheManager
}

func read(t *testing.T, app *fiber.App) *http.Response {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/read", nil))
	require.NoError(t, err)

	return resp
}

func TestReadBudget_AsksForAChallengePastTheSoftLimitAndLetsTheReaderOnOnceCleared(t *testing.T) {
	// given a reader who has used up the soft budget
	app, cacheManager := newReadBudgetApp(t, true)
	for range readSoftLimit {
		_, err := cacheManager.Allow(context.Background(), cache.RateLimitReadSoft.Key("ip:0.0.0.0"), readSoftLimit, cache.RateLimitReadSoft.TTL)
		require.NoError(t, err)
	}

	// when
	challenged := read(t, app)
	clearResp, err := app.Test(httptest.NewRequest(http.MethodPost, "/clear", nil))
	require.NoError(t, err)
	afterClear := read(t, app)

	// then
	assert.Equal(t, fiber.StatusTooManyRequests, challenged.StatusCode)
	assert.Equal(t, fiber.StatusNoContent, clearResp.StatusCode)
	assert.Equal(t, fiber.StatusOK, afterClear.StatusCode)
}

func TestReadBudget_WithoutTurnstileOnlyTheHardLimitApplies(t *testing.T) {
	// given
	app, cacheManager := newReadBudgetApp(t, false)
	for range readSoftLimit {
		_, err := cacheManager.Allow(context.Background(), cache.RateLimitReadSoft.Key("ip:0.0.0.0"), readSoftLimit, cache.RateLimitReadSoft.TTL)
		require.NoError(t, err)
	}

	// when
	resp := read(t, app)

	// then
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestReadBudget_BlocksPastTheDailyLimitEvenAfterAChallenge(t *testing.T) {
	// given a reader who cleared a challenge and then read the whole daily budget
	app, cacheManager := newReadBudgetApp(t, true)
	require.NoError(t, cacheManager.Set(context.Background(), cache.ReadChallengePassed.Key("ip:0.0.0.0"), true))
	for range readDailyLimit {
		_, err := cacheManager.Allow(context.Background(), cache.RateLimitReadDaily.Key("ip:0.0.0.0"), readDailyLimit, cache.RateLimitReadDaily.TTL)
		require.NoError(t, err)
	}

	// when
	resp := read(t, app)

	// then
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get(fiber.HeaderRetryAfter))
}
