package controllers

import (
	"io"
	"mime"
	"net/http"
	"testing"
	"testing/fstest"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestStaticController_Robots(t *testing.T) {
	tests := []struct {
		name        string
		privateMode bool
		want        string
	}{
		{name: "an open site", privateMode: false, want: "User-agent: *\nAllow: /\n"},
		{name: "a private site", privateMode: true, want: "User-agent: *\nDisallow: /\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h := testutil.NewHarness(t)
			h.SettingsService.EXPECT().GetBool(mock.Anything, config.SettingPrivateMode).Return(tc.privateMode)
			s := &Service{SettingsService: h.SettingsService}
			for _, setup := range s.getAllRobotsRoutes() {
				setup(h.App)
			}

			// when
			resp := h.NewRequest(http.MethodGet, "/robots.txt").DoResponse()
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			// then
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Contains(t, resp.Header.Get("Content-Type"), "text/plain")
			assert.Equal(t, tc.want, string(body))
		})
	}
}

func TestStaticController_SPA_ServesEmbeddedAssetForDottedPath(t *testing.T) {
	// given
	h := testutil.NewHarness(t)
	s := &Service{
		StaticFS: fstest.MapFS{
			"app.js": &fstest.MapFile{Data: []byte("console.log(1)")},
		},
	}
	for _, setup := range s.getAllSPARoutes() {
		setup(h.App)
	}

	// when
	status, body := h.NewRequest(http.MethodGet, "/app.js").Do()

	// then
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, string(body), "console.log(1)")
}

func TestStaticController_SPA_NotFoundPathIsA404WithTheShell(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "not found page", path: "/not-found", wantStatus: http.StatusNotFound},
		{name: "page", path: "/works", wantStatus: http.StatusOK},
		{name: "path the frontend redirects", path: "/egfwergergh", wantStatus: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h := testutil.NewHarness(t)
			s := &Service{
				StaticFS:    fstest.MapFS{},
				HTMLContent: "<html>shell</html>",
			}
			for _, setup := range s.getAllSPARoutes() {
				setup(h.App)
			}

			// when
			resp := h.NewRequest(http.MethodGet, tc.path).DoResponse()
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			// then
			assert.Equal(t, tc.wantStatus, resp.StatusCode)
			assert.Contains(t, resp.Header.Get("Content-Type"), "text/html")
			assert.Contains(t, string(body), "shell")
		})
	}
}

func TestStaticController_RegistersWebManifestMimeType(t *testing.T) {
	// given
	ext := ".webmanifest"

	// when
	got := mime.TypeByExtension(ext)

	// then
	assert.Equal(t, "application/manifest+json", got)
}
