package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequireClientHeader(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		headers    map[string]string
		wantStatus int
	}{
		{name: "a write to the api without the header is refused", method: http.MethodPost, path: "/api/v1/x", wantStatus: http.StatusForbidden},
		{name: "a write to the api with the header passes", method: http.MethodPost, path: "/api/v1/x", headers: map[string]string{"X-FFM-Client": "web"}, wantStatus: http.StatusOK},
		{name: "a write to the api with an empty header is refused", method: http.MethodDelete, path: "/api/v1/x", headers: map[string]string{"X-FFM-Client": ""}, wantStatus: http.StatusForbidden},
		{name: "a read of the api needs no header", method: http.MethodGet, path: "/api/v1/x", wantStatus: http.StatusOK},
		{name: "a write outside the api needs no header", method: http.MethodPost, path: "/outside", wantStatus: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			app := fiber.New()
			app.Use(RequireClientHeader())
			answer := func(ctx fiber.Ctx) error {
				return ctx.JSON(fiber.Map{"status": "ok"})
			}
			app.All("/api/v1/x", answer)
			app.All("/outside", answer)
			req := httptest.NewRequest(tc.method, tc.path, nil)
			for name, value := range tc.headers {
				req.Header.Set(name, value)
			}

			// when
			resp, err := app.Test(req)

			// then
			require.NoError(t, err)
			defer resp.Body.Close()
			assert.Equal(t, tc.wantStatus, resp.StatusCode)
			if tc.wantStatus == http.StatusForbidden {
				body, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				assert.JSONEq(t, `{"error":"missing client header"}`, string(body))
			}
		})
	}
}
