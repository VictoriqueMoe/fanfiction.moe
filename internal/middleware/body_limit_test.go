package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLimitBodies(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		body        string
		wantStatus  int
	}{
		{"a body within the limit passes", "application/json", `{"a":1}`, http.StatusOK},
		{"a body over the limit is refused", "application/json", `{"a":"` + strings.Repeat("x", 32) + `"}`, http.StatusRequestEntityTooLarge},
		{"an upload is left to its route", "multipart/form-data; boundary=x", "--x\r\nContent-Disposition: form-data; name=\"a\"\r\n\r\n" + strings.Repeat("x", 64) + "\r\n--x--\r\n", http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given a 16-byte limit
			settingsSvc := settings.NewMockService(t)
			settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingMaxBodySize).Return(16).Maybe()
			app := fiber.New(fiber.Config{StreamRequestBody: true, DisablePreParseMultipartForm: true})
			app.Use(LimitBodies(settingsSvc))
			app.Post("/target", func(ctx fiber.Ctx) error {
				return ctx.SendStatus(fiber.StatusOK)
			})
			req := httptest.NewRequest(http.MethodPost, "/target", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.contentType)

			// when
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			// then
			assert.Equal(t, tc.wantStatus, resp.StatusCode)
		})
	}
}
