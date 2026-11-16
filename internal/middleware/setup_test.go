package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLogLevel(t *testing.T) {
	tests := []struct {
		name   string
		status int
		slow   bool
		want   zerolog.Level
	}{
		{name: "a fast success is info", status: 200, slow: false, want: zerolog.InfoLevel},
		{name: "a slow success is raised to warn", status: 200, slow: true, want: zerolog.WarnLevel},
		{name: "a client error is warn", status: 404, slow: false, want: zerolog.WarnLevel},
		{name: "a slow client error stays warn", status: 429, slow: true, want: zerolog.WarnLevel},
		{name: "a server error is error", status: 500, slow: false, want: zerolog.ErrorLevel},
		{name: "a slow server error stays error", status: 503, slow: true, want: zerolog.ErrorLevel},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got := requestLogLevel(tc.status, tc.slow)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAnonymisedIP(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want string
	}{
		{name: "an ipv4 address keeps its /24", ip: "203.0.113.77", want: "203.0.113.0/24"},
		{name: "an ipv6 address keeps its /48", ip: "2001:db8:abcd:12:34::1", want: "2001:db8:abcd::/48"},
		{name: "an ipv4-mapped ipv6 address is treated as ipv4", ip: "::ffff:198.51.100.9", want: "198.51.100.0/24"},
		{name: "something that is not an address", ip: "not-an-ip", want: "unknown"},
		{name: "no address at all", ip: "", want: "unknown"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got := anonymisedIP(tc.ip)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestIsStreamedPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: "/uploads/covers/a.webp", want: true},
		{path: "/og-image/covers/a.jpg", want: true},
		{path: "/api/v1/fanfics/2e6b3538-6207-4abb-84fa-18dd17e926f1/download", want: true},
		{path: "/api/v1/me/backup", want: true},
		{path: "/api/v1/fanfics/2e6b3538-6207-4abb-84fa-18dd17e926f1", want: false},
		{path: "/api/v1/works", want: false},
		{path: "/uploadsish", want: false},
		{path: "/", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			// given
			app := fiber.New()
			app.Get("/*", func(ctx fiber.Ctx) error {
				return ctx.SendString(strconv.FormatBool(isStreamedPath(ctx)))
			})

			// when
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, tc.path, nil))
			require.NoError(t, err)
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			// then
			assert.Equal(t, strconv.FormatBool(tc.want), string(body))
		})
	}
}
