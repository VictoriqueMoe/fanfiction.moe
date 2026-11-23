package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	valkeymock "github.com/valkey-io/valkey-go/mock"
	"go.uber.org/mock/gomock"
)

type (
	limitedResponse struct {
		status     int
		body       []byte
		retryAfter string
	}
)

const (
	testLimit = 5
)

var (
	testLimitSetting = &config.SiteSettingDef{Key: "test_limit", Default: "5", Type: config.TypeInt}
	testNamespace    = cache.Namespace{Prefix: "test:namespace:", TTL: time.Minute}
	otherNamespace   = cache.Namespace{Prefix: "test:other-namespace:", TTL: time.Minute}
)

var (
	testUploaderID = uuid.MustParse("7c9e6679-7425-40de-944b-e07fc1f90ae7")
)

func limitSettings(t *testing.T, limit int) *settings.MockService {
	t.Helper()

	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetInt(mock.Anything, testLimitSetting).Return(limit).Maybe()

	return settingsSvc
}

func newTestRateLimiter(t *testing.T) *RateLimiter {
	t.Helper()

	return NewRateLimiter(cache.NewManager(engines.NewInMemory(0)), limitSettings(t, testLimit))
}

func postLimited(t *testing.T, app *fiber.App, path string) limitedResponse {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest("POST", path, nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return limitedResponse{status: resp.StatusCode, body: body, retryAfter: resp.Header.Get(fiber.HeaderRetryAfter)}
}

func limitedApp(limit fiber.Handler) *fiber.App {
	app := fiber.New()
	app.Post("/limited", limit, func(ctx fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"status": "ok"})
	})

	return app
}

func TestRateLimit_AllowsTheLimitThenRejects(t *testing.T) {
	cases := []struct {
		name      string
		namespace cache.Namespace
		limit     int
	}{
		{"a single attempt per window", cache.Namespace{Prefix: "test:single:", TTL: 5 * time.Second}, 1},
		{"several attempts per minute", cache.Namespace{Prefix: "test:minute:", TTL: time.Minute}, 10},
		{"a few attempts per hour", cache.Namespace{Prefix: "test:hour:", TTL: time.Hour}, 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			limiter := NewRateLimiter(cache.NewManager(engines.NewInMemory(0)), limitSettings(t, tc.limit))
			app := limitedApp(limiter.Limit(tc.namespace, testLimitSetting, ByClientIP))

			// when
			allowedStatuses := make([]int, 0, tc.limit)
			for range tc.limit {
				allowedStatuses = append(allowedStatuses, postLimited(t, app, "/limited").status)
			}
			overflow := postLimited(t, app, "/limited")

			// then
			for _, status := range allowedStatuses {
				assert.Equal(t, http.StatusOK, status)
			}
			require.Equal(t, http.StatusTooManyRequests, overflow.status)

			var payload map[string]string
			require.NoError(t, json.Unmarshal(overflow.body, &payload))
			assert.Equal(t, "too many requests, please try again later", payload["error"])

			retryAfter, err := strconv.Atoi(overflow.retryAfter)
			require.NoError(t, err)
			assert.Positive(t, retryAfter)
			assert.LessOrEqual(t, retryAfter, int(tc.namespace.TTL/time.Second))
		})
	}
}

func TestRateLimit_ReadsTheLimitFromSettingsOnEveryRequest(t *testing.T) {
	// given a limit an admin lowers from 5 to 1 after the first request
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetInt(mock.Anything, testLimitSetting).Return(testLimit).Once()
	settingsSvc.EXPECT().GetInt(mock.Anything, testLimitSetting).Return(1)
	app := limitedApp(NewRateLimiter(cache.NewManager(engines.NewInMemory(0)), settingsSvc).Limit(testNamespace, testLimitSetting, ByClientIP))

	// when
	first := postLimited(t, app, "/limited")
	second := postLimited(t, app, "/limited")

	// then the new limit applies without a restart
	assert.Equal(t, http.StatusOK, first.status)
	assert.Equal(t, http.StatusTooManyRequests, second.status)
}

func TestRateLimit_AnEmptySubjectIsNotLimited(t *testing.T) {
	// given a subject that exempts every caller
	app := limitedApp(newTestRateLimiter(t).Limit(testNamespace, testLimitSetting, func(fiber.Ctx) (string, error) {
		return "", nil
	}))

	// when
	var lastStatus int
	for range testLimit + 1 {
		lastStatus = postLimited(t, app, "/limited").status
	}

	// then
	assert.Equal(t, http.StatusOK, lastStatus)
}

func TestRateLimitByClientIP_KeysOnResolvedClientIP(t *testing.T) {
	cases := []struct {
		name       string
		ipForCall  func(call int) string
		wantStatus int
	}{
		{"one client uses up its own limit", func(int) string { return "203.0.113.7" }, http.StatusTooManyRequests},
		{"separate clients keep separate limits", func(call int) string { return fmt.Sprintf("203.0.113.%d", call) }, http.StatusOK},
		{"rotating addresses inside one ipv6 /64 shares a limit", func(call int) string { return fmt.Sprintf("2001:db8:1:1::%x", call) }, http.StatusTooManyRequests},
		{"separate ipv6 /64 networks keep separate limits", func(call int) string { return fmt.Sprintf("2001:db8:1:%x::1", call) }, http.StatusOK},
		{"an ipv4 mapped address shares its ipv4 limit", func(call int) string {
			if call%2 == 0 {
				return "::ffff:203.0.113.7"
			}
			return "203.0.113.7"
		}, http.StatusTooManyRequests},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			call := 0
			app := fiber.New()
			app.Use(func(ctx fiber.Ctx) error {
				call++
				ctx.SetLocal("client_ip", tc.ipForCall(call))
				return ctx.Next()
			})
			app.Post("/limited", newTestRateLimiter(t).Limit(testNamespace, testLimitSetting, ByClientIP), func(ctx fiber.Ctx) error {
				return ctx.JSON(fiber.Map{"status": "ok"})
			})

			// when
			var lastStatus int
			for range testLimit + 1 {
				lastStatus = postLimited(t, app, "/limited").status
			}

			// then
			assert.Equal(t, tc.wantStatus, lastStatus)
		})
	}
}

func TestRateLimitByAccount_KeysOnBodyFieldNotIP(t *testing.T) {
	cases := []struct {
		name       string
		bodyFor    func(call int) string
		ipFor      func(call int) string
		wantStatus int
	}{
		{"rotating IPs cannot escape one account's limit", func(int) string { return `{"username":"Victorique","password":"x"}` }, func(call int) string { return fmt.Sprintf("203.0.113.%d", call) }, http.StatusTooManyRequests},
		{"case and whitespace do not make a new key", func(call int) string {
			if call%2 == 0 {
				return `{"username":" victorique ","password":"x"}`
			}
			return `{"username":"VICTORIQUE","password":"x"}`
		}, func(call int) string { return fmt.Sprintf("203.0.113.%d", call) }, http.StatusTooManyRequests},
		{"different accounts keep separate limits", func(call int) string { return fmt.Sprintf(`{"username":"user%d","password":"x"}`, call) }, func(int) string { return "203.0.113.7" }, http.StatusOK},
		{"unparseable body falls back to the client IP", func(int) string { return "not json" }, func(int) string { return "203.0.113.7" }, http.StatusTooManyRequests},
		{"missing field falls back to the client IP", func(int) string { return `{"password":"x"}` }, func(int) string { return "203.0.113.7" }, http.StatusTooManyRequests},
		{"an oversized account value is still limited", func(int) string { return `{"username":"` + strings.Repeat("a", 4096) + `","password":"x"}` }, func(call int) string { return fmt.Sprintf("203.0.113.%d", call) }, http.StatusTooManyRequests},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			app := fiber.New()
			call := 0
			app.Use(func(ctx fiber.Ctx) error {
				ctx.SetLocal("client_ip", tc.ipFor(call))
				return ctx.Next()
			})
			app.Post("/limited", newTestRateLimiter(t).Limit(testNamespace, testLimitSetting, ByAccount("username")), func(ctx fiber.Ctx) error {
				return ctx.JSON(fiber.Map{"status": "ok"})
			})

			// when
			var lastStatus int
			for call = 0; call <= testLimit; call++ {
				req := httptest.NewRequest("POST", "/limited", strings.NewReader(tc.bodyFor(call)))
				req.Header.Set("Content-Type", "application/json")
				resp, err := app.Test(req)
				require.NoError(t, err)
				lastStatus = resp.StatusCode
				resp.Body.Close()
			}

			// then
			assert.Equal(t, tc.wantStatus, lastStatus)
		})
	}
}

func TestRateLimit_OneCountPerNamespace(t *testing.T) {
	cases := []struct {
		name            string
		secondNamespace cache.Namespace
		wantStatus      int
	}{
		{"routes on different namespaces keep separate counts", otherNamespace, http.StatusOK},
		{"routes on the same namespace share one count", testNamespace, http.StatusTooManyRequests},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			userID := uuid.New()
			limiter := newTestRateLimiter(t)

			app := fiber.New()
			app.Use(func(ctx fiber.Ctx) error {
				auth.Remember(ctx, &model.User{ID: userID}, nil)
				return ctx.Next()
			})
			app.Post("/first", limiter.Limit(testNamespace, testLimitSetting, ByUser), func(ctx fiber.Ctx) error {
				return ctx.JSON(fiber.Map{"status": "ok"})
			})
			app.Post("/second", limiter.Limit(tc.secondNamespace, testLimitSetting, ByUser), func(ctx fiber.Ctx) error {
				return ctx.JSON(fiber.Map{"status": "ok"})
			})

			// when
			for range testLimit {
				require.Equal(t, http.StatusOK, postLimited(t, app, "/first").status)
			}
			got := postLimited(t, app, "/second")

			// then
			assert.Equal(t, tc.wantStatus, got.status)
		})
	}
}

func TestRateLimit_ZeroTurnsALimitOff(t *testing.T) {
	// given
	app := limitedApp(NewRateLimiter(cache.NewManager(engines.NewInMemory(0)), limitSettings(t, 0)).Limit(testNamespace, testLimitSetting, ByClientIP))

	// when
	var lastStatus int
	for range testLimit + 1 {
		lastStatus = postLimited(t, app, "/limited").status
	}

	// then
	assert.Equal(t, http.StatusOK, lastStatus)
}

func TestRateLimitByUploader_CountsOnlyRequestsCarryingFiles(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		want        int
	}{
		{name: "a request with files uses up the member's limit", contentType: "multipart/form-data; boundary=x", want: http.StatusTooManyRequests},
		{name: "a plain comment is not counted", contentType: "application/json", want: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			app := fiber.New()
			app.Use(func(ctx fiber.Ctx) error {
				auth.Remember(ctx, &model.User{ID: testUploaderID}, nil)
				return ctx.Next()
			})
			app.Post("/limited", newTestRateLimiter(t).Limit(testNamespace, testLimitSetting, ByUploader), func(ctx fiber.Ctx) error {
				return ctx.SendStatus(fiber.StatusOK)
			})

			// when
			var lastStatus int
			for range testLimit + 1 {
				req := httptest.NewRequest(http.MethodPost, "/limited", nil)
				req.Header.Set(fiber.HeaderContentType, tc.contentType)
				resp, err := app.Test(req)
				require.NoError(t, err)
				resp.Body.Close()
				lastStatus = resp.StatusCode
			}

			// then
			assert.Equal(t, tc.want, lastStatus)
		})
	}
}

func TestRateLimitByUploader_EachMemberHasTheirOwnLimit(t *testing.T) {
	// given
	call := 0
	app := fiber.New()
	app.Use(func(ctx fiber.Ctx) error {
		call++
		auth.Remember(ctx, &model.User{ID: uuid.NewSHA1(uuid.Nil, []byte(strconv.Itoa(call)))}, nil)
		return ctx.Next()
	})
	app.Post("/limited", newTestRateLimiter(t).Limit(testNamespace, testLimitSetting, ByUploader), func(ctx fiber.Ctx) error {
		return ctx.SendStatus(fiber.StatusOK)
	})

	// when every request comes from a different member
	var lastStatus int
	for range testLimit + 1 {
		req := httptest.NewRequest(http.MethodPost, "/limited", nil)
		req.Header.Set(fiber.HeaderContentType, "multipart/form-data; boundary=x")
		resp, err := app.Test(req)
		require.NoError(t, err)
		resp.Body.Close()
		lastStatus = resp.StatusCode
	}

	// then nobody is held back by anyone else's uploads
	assert.Equal(t, http.StatusOK, lastStatus)
}

func TestRateLimitByUser_RefusesToRunWithoutAUser(t *testing.T) {
	// given
	reached := false
	app := fiber.New()
	app.Post("/limited", newTestRateLimiter(t).Limit(testNamespace, testLimitSetting, ByUser), func(ctx fiber.Ctx) error {
		reached = true
		return ctx.JSON(fiber.Map{"status": "ok"})
	})

	// when
	got := postLimited(t, app, "/limited")

	// then a mis-mounted limiter is a loud wiring error, never one shared anonymous count
	assert.Equal(t, http.StatusInternalServerError, got.status)
	assert.False(t, reached)
}

func TestRateLimit_FailsOpenWhenTheStoreFails(t *testing.T) {
	cases := []struct {
		name         string
		manager      func(t *testing.T) *cache.Manager
		wantOverflow int
	}{
		{
			name: "valkey failing lets that request through and the fallback counts the rest",
			manager: func(t *testing.T) *cache.Manager {
				client := valkeymock.NewClient(gomock.NewController(t))
				client.EXPECT().
					Do(gomock.Any(), gomock.Any()).
					Return(valkeymock.ErrorResult(errors.New("connection refused"))).
					Times(1)

				return cache.NewManager(engines.NewValkeyWithClient(client), engines.NewInMemory(0))
			},
			wantOverflow: http.StatusTooManyRequests,
		},
		{
			name: "no engine at all lets every request through",
			manager: func(*testing.T) *cache.Manager {
				return cache.NewManager()
			},
			wantOverflow: http.StatusOK,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			app := limitedApp(NewRateLimiter(tc.manager(t), limitSettings(t, testLimit)).Limit(testNamespace, testLimitSetting, ByClientIP))

			// when
			allowedStatuses := make([]int, 0, testLimit+1)
			for range testLimit + 1 {
				allowedStatuses = append(allowedStatuses, postLimited(t, app, "/limited").status)
			}
			overflow := postLimited(t, app, "/limited")

			// then
			for _, status := range allowedStatuses {
				assert.Equal(t, http.StatusOK, status)
			}
			assert.Equal(t, tc.wantOverflow, overflow.status)
		})
	}
}

func TestBoundSubject(t *testing.T) {
	long := "account:username:" + strings.Repeat("a", maxSubjectLength)

	cases := []struct {
		name       string
		subject    string
		wantKept   bool
		wantHashed bool
	}{
		{"a normal subject is kept verbatim", "ip:203.0.113.7", true, false},
		{"a subject at the limit is kept verbatim", strings.Repeat("a", maxSubjectLength), true, false},
		{"an oversized subject is hashed", long, false, true},
		{"a subject claiming the hashed prefix is hashed", hashedSubjectPrefix + "deadbeef", false, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got := boundSubject(tc.subject)

			// then
			assert.LessOrEqual(t, len(got), maxSubjectLength)
			assert.Equal(t, tc.wantKept, got == tc.subject)
			assert.Equal(t, tc.wantHashed, strings.HasPrefix(got, hashedSubjectPrefix))
		})
	}
}

func TestBoundSubject_DistinctOversizedSubjectsStayDistinct(t *testing.T) {
	// given
	first := strings.Repeat("a", 4096)
	second := strings.Repeat("a", 4095) + "b"

	// when
	firstBound := boundSubject(first)
	secondBound := boundSubject(second)

	// then
	assert.NotEqual(t, firstBound, secondBound)
	assert.Equal(t, firstBound, boundSubject(first))
}

func TestRetryAfterSeconds(t *testing.T) {
	cases := []struct {
		name      string
		remaining time.Duration
		want      int64
	}{
		{"an elapsed window still asks for a second", 0, 1},
		{"a millisecond rounds up", time.Millisecond, 1},
		{"a whole second", time.Second, 1},
		{"just over a second rounds up", time.Second + time.Millisecond, 2},
		{"a full minute", time.Minute, 60},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got := retryAfterSeconds(tc.remaining)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}
