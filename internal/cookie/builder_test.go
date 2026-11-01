package cookie

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	testName       = "ffm_test"
	testValue      = "9f8e7d6c5b4a39281706f5e4d3c2b1a09f8e7d6c5b4a39281706f5e4d3c2b1a0"
	httpsBaseURL   = "https://fanfiction.test"
	httpBaseURL    = "http://localhost:4330"
	testLifetime   = 10 * time.Minute
	testMaxAge     = 600
	testCookiePath = "/api/v1/auth/example"
)

func newTestBuilder(t *testing.T, baseURL string, lifetime Lifetime) *Builder {
	t.Helper()

	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(baseURL)

	return NewBuilder(settingsSvc, testName, lifetime)
}

func setCookieHeader(t *testing.T, built *fiber.Cookie) string {
	t.Helper()

	app := fiber.New()
	app.Get(testCookiePath, func(c fiber.Ctx) error {
		c.Cookie(built)

		return c.SendStatus(fiber.StatusNoContent)
	})

	resp, err := app.Test(httptest.NewRequestWithContext(t.Context(), http.MethodGet, testCookiePath, nil))
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = resp.Body.Close()
	})

	return resp.Header.Get("Set-Cookie")
}

func readToken(t *testing.T, builder *Builder, cookies []*http.Cookie) (string, int) {
	t.Helper()

	app := fiber.New()
	app.Get(testCookiePath, func(c fiber.Ctx) error {
		read, err := builder.Token(c)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}

		return c.SendString(read)
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, testCookiePath, nil)
	for _, sent := range cookies {
		req.AddCookie(sent)
	}

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return string(body), resp.StatusCode
}

func TestCookie_NamesAndFlagsTheCookieForTheBaseURLsScheme(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		want    *fiber.Cookie
	}{
		{
			name:    "https uses the host prefix and Secure",
			baseURL: httpsBaseURL,
			want:    &fiber.Cookie{Name: "__Host-ffm_test", Value: testValue, Path: "/", MaxAge: testMaxAge, Secure: true, HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode},
		},
		{
			name:    "local http uses the bare name",
			baseURL: httpBaseURL,
			want:    &fiber.Cookie{Name: "ffm_test", Value: testValue, Path: "/", MaxAge: testMaxAge, HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			builder := newTestBuilder(t, tc.baseURL, Fixed(testLifetime))

			// when
			built, err := builder.Cookie(t.Context(), testValue)

			// then it has no Domain, so no sibling subdomain can read or shadow it
			require.NoError(t, err)
			assert.Equal(t, tc.want, built)
		})
	}
}

func TestCookie_SerialisesWithHttpOnlySecureAndSameSiteLax(t *testing.T) {
	// given
	builder := newTestBuilder(t, httpsBaseURL, Fixed(testLifetime))
	built, err := builder.Cookie(t.Context(), testValue)
	require.NoError(t, err)

	// when
	header := setCookieHeader(t, built)

	// then
	assert.Equal(t, "__Host-ffm_test="+testValue+"; max-age=600; path=/; HttpOnly; secure; SameSite=Lax", header)
}

func TestCookie_AsksTheLifetimeEachTime(t *testing.T) {
	// given a lifetime read from a setting that changes between two cookies
	lifetimes := []time.Duration{30 * 24 * time.Hour, 7 * 24 * time.Hour}
	asked := 0
	builder := newTestBuilder(t, httpsBaseURL, func(context.Context) time.Duration {
		lifetime := lifetimes[asked]
		asked++

		return lifetime
	})

	// when
	first, firstErr := builder.Cookie(t.Context(), testValue)
	second, secondErr := builder.Cookie(t.Context(), testValue)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, 30*24*60*60, first.MaxAge)
	assert.Equal(t, 7*24*60*60, second.MaxAge)
}

func TestCookie_RefusesABaseURLThatDoesNotParse(t *testing.T) {
	// given the lifetime is never asked, because the name depends on the scheme
	builder := newTestBuilder(t, "https://fanfiction.test/%zz", func(context.Context) time.Duration {
		t.Error("the lifetime was asked before the scheme was known")

		return testLifetime
	})

	// when
	built, err := builder.Cookie(t.Context(), testValue)

	// then
	require.ErrorContains(t, err, "parse base_url")
	assert.Nil(t, built)
}

func TestBrowserCookie_HasNoMaxAgeSoItEndsWithTheBrowser(t *testing.T) {
	// given
	builder := newTestBuilder(t, httpsBaseURL, Fixed(testLifetime))
	built, err := builder.BrowserCookie(t.Context(), testValue)
	require.NoError(t, err)

	// when
	header := setCookieHeader(t, built)

	// then
	assert.Equal(t, &fiber.Cookie{Name: "__Host-ffm_test", Value: testValue, Path: "/", Secure: true, HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode}, built)
	assert.NotContains(t, header, "max-age")
	assert.NotContains(t, header, "expires")
}

func TestExpiredCookie_ClearsTheCookieUnderTheSameName(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		want    *fiber.Cookie
	}{
		{
			name:    "https",
			baseURL: httpsBaseURL,
			want:    &fiber.Cookie{Name: "__Host-ffm_test", Path: "/", MaxAge: -1, Secure: true, HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode},
		},
		{
			name:    "http",
			baseURL: httpBaseURL,
			want:    &fiber.Cookie{Name: "ffm_test", Path: "/", MaxAge: -1, HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			builder := newTestBuilder(t, tc.baseURL, Fixed(testLifetime))

			// when
			cleared, err := builder.ExpiredCookie(t.Context())

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, cleared)
		})
	}
}

func TestExpiredCookie_SerialisesAsMaxAgeZero(t *testing.T) {
	// given
	builder := newTestBuilder(t, httpsBaseURL, Fixed(testLifetime))
	cleared, err := builder.ExpiredCookie(t.Context())
	require.NoError(t, err)

	// when
	header := setCookieHeader(t, cleared)

	// then the browser drops the cookie at once
	assert.Contains(t, header, "__Host-ffm_test=;")
	assert.Contains(t, header, "max-age=0")
}

func TestToken_ReadsOnlyTheNameForTheBaseURLsScheme(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		cookies []*http.Cookie
		want    string
	}{
		{name: "the prefixed cookie under https", baseURL: httpsBaseURL, cookies: []*http.Cookie{{Name: "__Host-ffm_test", Value: testValue}}, want: testValue},
		{name: "the bare cookie under http", baseURL: httpBaseURL, cookies: []*http.Cookie{{Name: "ffm_test", Value: testValue}}, want: testValue},
		{name: "a bare cookie planted under https is ignored", baseURL: httpsBaseURL, cookies: []*http.Cookie{{Name: "ffm_test", Value: testValue}}, want: ""},
		{name: "a prefixed cookie under http is ignored", baseURL: httpBaseURL, cookies: []*http.Cookie{{Name: "__Host-ffm_test", Value: testValue}}, want: ""},
		{name: "another cookie's value is never read", baseURL: httpsBaseURL, cookies: []*http.Cookie{{Name: "__Host-ffm_other", Value: testValue}}, want: ""},
		{name: "no cookie at all", baseURL: httpsBaseURL, want: ""},
		{name: "an empty cookie", baseURL: httpsBaseURL, cookies: []*http.Cookie{{Name: "__Host-ffm_test"}}, want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			builder := newTestBuilder(t, tc.baseURL, Fixed(testLifetime))

			// when
			read, status := readToken(t, builder, tc.cookies)

			// then a missing cookie is no token rather than an error
			assert.Equal(t, fiber.StatusOK, status)
			assert.Equal(t, tc.want, read)
		})
	}
}

func TestToken_RefusesABaseURLThatDoesNotParse(t *testing.T) {
	// given
	builder := newTestBuilder(t, "https://fanfiction.test/%zz", Fixed(testLifetime))

	// when
	read, status := readToken(t, builder, []*http.Cookie{{Name: "__Host-ffm_test", Value: testValue}})

	// then
	assert.Equal(t, fiber.StatusInternalServerError, status)
	assert.Contains(t, read, "parse base_url")
}

func TestFixed_AlwaysAnswersTheSameLifetime(t *testing.T) {
	// given
	lifetime := Fixed(testLifetime)

	// when
	first := lifetime(t.Context())
	second := lifetime(t.Context())

	// then
	assert.Equal(t, testLifetime, first)
	assert.Equal(t, testLifetime, second)
}
