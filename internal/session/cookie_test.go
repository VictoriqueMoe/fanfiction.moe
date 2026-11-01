package session

import (
	"testing"

	"fanfiction.moe/internal/config"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	httpsBaseURL = "https://fanfiction.test"
	httpBaseURL  = "http://localhost:4330"
)

func TestCookie_UsesTheHostPrefixAndSecureWhenBaseURLIsHTTPS(t *testing.T) {
	// given
	mgr, _, settingsSvc := newTestManager(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpsBaseURL)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(testDurationDays)

	// when
	cookie, err := mgr.Cookie(t.Context(), testToken)

	// then
	require.NoError(t, err)
	assert.Equal(t, &fiber.Cookie{
		Name:     "__Host-ffm_session",
		Value:    testToken,
		Path:     "/",
		MaxAge:   testDurationDays * 24 * 60 * 60,
		Secure:   true,
		HTTPOnly: true,
		SameSite: fiber.CookieSameSiteLaxMode,
	}, cookie)
}

func TestCookie_UsesTheBareNameWithoutSecureWhenBaseURLIsHTTP(t *testing.T) {
	// given
	mgr, _, settingsSvc := newTestManager(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpBaseURL)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(testDurationDays)

	// when
	cookie, err := mgr.Cookie(t.Context(), testToken)

	// then
	require.NoError(t, err)
	assert.Equal(t, &fiber.Cookie{
		Name:     "ffm_session",
		Value:    testToken,
		Path:     "/",
		MaxAge:   testDurationDays * 24 * 60 * 60,
		HTTPOnly: true,
		SameSite: fiber.CookieSameSiteLaxMode,
	}, cookie)
}

func TestGrantCookie_LastsTheConfiguredDaysWhenRemembered(t *testing.T) {
	// given
	mgr, _, settingsSvc := newTestManager(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpsBaseURL)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(testDurationDays)

	// when
	cookie, err := mgr.GrantCookie(t.Context(), testToken, true)

	// then
	require.NoError(t, err)
	assert.Equal(t, testDurationDays*24*60*60, cookie.MaxAge)
}

func TestGrantCookie_EndsWithTheBrowserWhenNotRemembered(t *testing.T) {
	// given
	mgr, _, settingsSvc := newTestManager(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpsBaseURL)

	// when
	cookie, err := mgr.GrantCookie(t.Context(), testToken, false)

	// then
	require.NoError(t, err)
	assert.Equal(t, &fiber.Cookie{
		Name:     "__Host-ffm_session",
		Value:    testToken,
		Path:     "/",
		Secure:   true,
		HTTPOnly: true,
		SameSite: fiber.CookieSameSiteLaxMode,
	}, cookie)
}

func TestExpiredCookie_ClearsTheSessionCookieUnderTheSameName(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		want    *fiber.Cookie
	}{
		{
			name:    "https",
			baseURL: httpsBaseURL,
			want:    &fiber.Cookie{Name: "__Host-ffm_session", Path: "/", MaxAge: -1, Secure: true, HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode},
		},
		{
			name:    "http",
			baseURL: httpBaseURL,
			want:    &fiber.Cookie{Name: "ffm_session", Path: "/", MaxAge: -1, HTTPOnly: true, SameSite: fiber.CookieSameSiteLaxMode},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			mgr, _, settingsSvc := newTestManager(t)
			settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(tc.baseURL)

			// when
			cookie, err := mgr.ExpiredCookie(t.Context())

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, cookie)
		})
	}
}
