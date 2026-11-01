package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHostAuthorization(t *testing.T) {
	tests := []struct {
		name       string
		baseURL    string
		host       string
		wantStatus int
	}{
		{name: "matching host", baseURL: "https://fanfiction.moe", host: "fanfiction.moe", wantStatus: http.StatusOK},
		{name: "other host", baseURL: "https://fanfiction.moe", host: "evil.example", wantStatus: http.StatusForbidden},
		{name: "loopback ip against a public base url", baseURL: "https://fanfiction.moe", host: "127.0.0.1", wantStatus: http.StatusForbidden},
		{name: "localhost", baseURL: "http://localhost:4330", host: "localhost:4330", wantStatus: http.StatusOK},
		{name: "ipv4 loopback against localhost", baseURL: "http://localhost:4330", host: "127.0.0.1:4330", wantStatus: http.StatusOK},
		{name: "ipv6 loopback against localhost", baseURL: "http://localhost:4330", host: "[::1]:4330", wantStatus: http.StatusOK},
		{name: "lan ip against localhost", baseURL: "http://localhost:4330", host: "192.168.1.20:4330", wantStatus: http.StatusForbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			settingsSvc := settings.NewMockService(t)
			settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(tc.baseURL).Maybe()
			app := fiber.New()
			app.Use(HostAuthorization(settingsSvc))
			app.Get("/page", func(ctx fiber.Ctx) error {
				return ctx.SendStatus(http.StatusOK)
			})
			req := httptest.NewRequest(http.MethodGet, "/page", nil)
			req.Host = tc.host

			// when
			resp, err := app.Test(req)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.wantStatus, resp.StatusCode)
		})
	}
}
