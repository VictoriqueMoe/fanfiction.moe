package controllers

import (
	"io"
	"mime"
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/chat"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/dronebl/feed"
	fanficsvc "fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/og"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/sitemap"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newUploadsHarness(t *testing.T) (*testutil.Harness, *testutil.LocalStorage) {
	h := testutil.NewHarness(t)
	store := testutil.NewLocalStorage(t)
	stories := fanficsvc.NewMockService(t)
	stories.EXPECT().CanSeeUpload(mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
	letters := chat.NewMockService(t)
	letters.EXPECT().CanSeeUpload(mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
	s := &Service{StorageService: store.Service, FanficService: stories, ChatService: letters, AuthService: h.AuthService}
	for _, setup := range s.getAllUploadRoutes() {
		setup(h.App)
	}

	return h, store
}

func TestStaticController_Uploads_RefusesAFileTheViewerMayNotSee(t *testing.T) {
	tests := []struct {
		name    string
		stories bool
		letters bool
	}{
		{name: "a letter picture from a conversation the viewer is not in", stories: true, letters: false},
		{name: "a cover of a story the viewer cannot read", stories: false, letters: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given a stored file whose owner refuses this viewer
			h := testutil.NewHarness(t)
			store := testutil.NewLocalStorage(t)
			store.Put("chat/pic.webp", "secret", time.Now())
			stories := fanficsvc.NewMockService(t)
			stories.EXPECT().CanSeeUpload(mock.Anything, "chat/pic.webp", uuid.Nil).Return(tt.stories, nil)
			letters := chat.NewMockService(t)
			letters.EXPECT().CanSeeUpload(mock.Anything, "chat/pic.webp", uuid.Nil).Return(tt.letters, nil).Maybe()
			s := &Service{StorageService: store.Service, FanficService: stories, ChatService: letters, AuthService: h.AuthService}
			for _, setup := range s.getAllUploadRoutes() {
				setup(h.App)
			}

			// when
			status, body := h.NewRequest(http.MethodGet, "/uploads/chat/pic.webp").Do()

			// then
			assert.Equal(t, http.StatusNotFound, status)
			assert.NotContains(t, string(body), "secret")
		})
	}
}

func TestStaticController_Uploads_ServesFileAnd404(t *testing.T) {
	// given
	h, store := newUploadsHarness(t)
	store.Put("posts/pic.txt", "hello", time.Now())
	store.ExpectMissing("posts/missing.txt")

	// when
	okStatus, okBody := h.NewRequest(http.MethodGet, "/uploads/posts/pic.txt").Do()
	missStatus, _ := h.NewRequest(http.MethodGet, "/uploads/posts/missing.txt").Do()
	stagingStatus, _ := h.NewRequest(http.MethodGet, "/uploads/.staging/upload-1/pic.txt").Do()

	// then
	assert.Equal(t, http.StatusOK, okStatus)
	assert.Equal(t, "hello", string(okBody))
	assert.Equal(t, http.StatusNotFound, missStatus)
	assert.Equal(t, http.StatusNotFound, stagingStatus)
}

func TestStaticController_Uploads_Headers(t *testing.T) {
	// given
	h, store := newUploadsHarness(t)
	modTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	store.Put("posts/pic.webp", "0123456789", modTime)

	// when
	resp := h.NewRequest(http.MethodGet, "/uploads/posts/pic.webp").DoResponse()

	// then
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "image/webp", resp.Header.Get("Content-Type"))
	assert.Empty(t, resp.Header.Get("Accept-Ranges"))
	assert.Equal(t, modTime.Format(http.TimeFormat), resp.Header.Get("Last-Modified"))
	assert.NotEmpty(t, resp.Header.Get("ETag"))
	assert.Equal(t, "10", resp.Header.Get("Content-Length"))
}

func TestStaticController_Uploads_IgnoresARangeAndSendsTheWholeFile(t *testing.T) {
	// given
	h, store := newUploadsHarness(t)
	store.Put("posts/digits.txt", "0123456789", time.Now())

	// when
	status, body := h.NewRequest(http.MethodGet, "/uploads/posts/digits.txt").WithHeader("Range", "bytes=2-5").Do()

	// then
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "0123456789", string(body))
}

func TestStaticController_Uploads_ConditionalRequests(t *testing.T) {
	// given
	h, store := newUploadsHarness(t)
	modTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	store.Put("posts/pic.txt", "hello", modTime)
	first := h.NewRequest(http.MethodGet, "/uploads/posts/pic.txt").DoResponse()
	etag := first.Header.Get("ETag")

	tests := []struct {
		name       string
		header     string
		value      string
		wantStatus int
	}{
		{name: "matching etag", header: "If-None-Match", value: etag, wantStatus: http.StatusNotModified},
		{name: "other etag", header: "If-None-Match", value: `W/"nope"`, wantStatus: http.StatusOK},
		{name: "not modified since", header: "If-Modified-Since", value: modTime.Format(http.TimeFormat), wantStatus: http.StatusNotModified},
		{name: "modified since", header: "If-Modified-Since", value: modTime.Add(-time.Hour).Format(http.TimeFormat), wantStatus: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			resp := h.NewRequest(http.MethodGet, "/uploads/posts/pic.txt").WithHeader(tc.header, tc.value).DoResponse()

			// then
			assert.Equal(t, tc.wantStatus, resp.StatusCode)
		})
	}
}

func TestStaticController_Uploads_UnconfiguredBackendIs503(t *testing.T) {
	// given
	h, store := newUploadsHarness(t)
	store.ExpectOnUnconfiguredS3("posts/in-s3.png")

	// when
	status, _ := h.NewRequest(http.MethodGet, "/uploads/posts/in-s3.png").Do()

	// then
	assert.Equal(t, http.StatusServiceUnavailable, status)
}

func TestStaticController_Uploads_HeadSendsNoBody(t *testing.T) {
	// given
	h, store := newUploadsHarness(t)
	store.Put("posts/pic.txt", "hello", time.Now())

	// when
	resp := h.NewRequest(http.MethodHead, "/uploads/posts/pic.txt").DoResponse()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	// then
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "5", resp.Header.Get("Content-Length"))
	assert.Empty(t, body)
}

func TestSitemapController_ServesRobotsAndTDMRep(t *testing.T) {
	// given
	h := testutil.NewHarness(t)
	pages := sitemap.NewMockService(t)
	pages.EXPECT().Robots(mock.Anything).Return([]byte("User-agent: *\n"))
	pages.EXPECT().TDMRep(mock.Anything).Return([]byte(`[{"location":"/*"}]`), nil)
	s := &Service{SitemapService: pages}
	for _, setup := range s.getAllSitemapRoutes() {
		setup(h.App)
	}

	// when
	robots := h.NewRequest(http.MethodGet, "/robots.txt").DoResponse()
	robotsBody, robotsErr := io.ReadAll(robots.Body)
	tdm := h.NewRequest(http.MethodGet, "/.well-known/tdmrep.json").DoResponse()

	// then
	require.NoError(t, robotsErr)
	assert.Equal(t, http.StatusOK, robots.StatusCode)
	assert.Contains(t, robots.Header.Get("Content-Type"), "text/plain")
	assert.Equal(t, "User-agent: *\n", string(robotsBody))
	assert.Equal(t, http.StatusOK, tdm.StatusCode)
	assert.Equal(t, "application/json", tdm.Header.Get("Content-Type"))
}

func TestSitemapController_ServesTheAppLinksFile(t *testing.T) {
	// given
	h := testutil.NewHarness(t)
	pages := sitemap.NewMockService(t)
	pages.EXPECT().AppLinks(mock.Anything).Return([]byte(`[]`), nil)
	s := &Service{SitemapService: pages}
	for _, setup := range s.getAllSitemapRoutes() {
		setup(h.App)
	}

	// when
	links := h.NewRequest(http.MethodGet, "/.well-known/assetlinks.json").DoResponse()
	body, err := io.ReadAll(links.Body)

	// then
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, links.StatusCode)
	assert.Equal(t, "application/json", links.Header.Get("Content-Type"))
	assert.JSONEq(t, `[]`, string(body))
}

func TestSitemapController_ServesTheIndexAndItsFiles(t *testing.T) {
	// given a crawler-allowlisted caller and a sitemap with one stories file
	h := testutil.NewHarness(t)
	cacheMgr := cache.NewManager(engines.NewInMemory(1 << 20))
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingDroneBLAllowlist).Return("0.0.0.0")
	siteSettings.EXPECT().Get(mock.Anything, mock.Anything).Return("").Maybe()
	pages := sitemap.NewMockService(t)
	pages.EXPECT().Index(mock.Anything).Return([]byte("<sitemapindex/>"), nil)
	pages.EXPECT().Pages(mock.Anything).Return([]byte("<urlset/>"), nil)
	pages.EXPECT().Stories(mock.Anything, 0).Return([]byte("<urlset>stories</urlset>"), nil)
	pages.EXPECT().Categories(mock.Anything, 7).Return(nil, sitemap.ErrNoSuchFile)
	pages.EXPECT().Stories(mock.Anything, -1).Return(nil, sitemap.ErrNoSuchFile)
	s := &Service{
		SitemapService: pages,
		CrawlerChecker: dronebl.New(siteSettings, cacheMgr, nil, feed.New(siteSettings, cacheMgr), h.AuthzService),
		AuthService:    h.AuthService,
	}
	for _, setup := range s.getAllSitemapRoutes() {
		setup(h.App)
	}

	// when
	index := h.NewRequest(http.MethodGet, "/sitemap.xml").DoResponse()
	staticPages := h.NewRequest(http.MethodGet, "/sitemap/pages.xml").DoResponse()
	stories := h.NewRequest(http.MethodGet, "/sitemap/stories/0.xml").DoResponse()
	storiesBody, storiesErr := io.ReadAll(stories.Body)
	missing := h.NewRequest(http.MethodGet, "/sitemap/categories/7.xml").DoResponse()
	notANumber := h.NewRequest(http.MethodGet, "/sitemap/stories/abc.xml").DoResponse()

	// then
	require.NoError(t, storiesErr)
	assert.Equal(t, http.StatusOK, index.StatusCode)
	assert.Equal(t, "application/xml; charset=utf-8", index.Header.Get("Content-Type"))
	assert.Equal(t, http.StatusOK, staticPages.StatusCode)
	assert.Equal(t, http.StatusOK, stories.StatusCode)
	assert.Equal(t, "<urlset>stories</urlset>", string(storiesBody))
	assert.Equal(t, http.StatusNotFound, missing.StatusCode)
	assert.Equal(t, http.StatusNotFound, notANumber.StatusCode)
}

func TestStaticController_SPA_PutsThePageMetaInTheShell(t *testing.T) {
	// given
	h := testutil.NewHarness(t)
	resolver := og.NewMockResolver(t)
	resolver.EXPECT().Resolve(mock.Anything, "/users/abc").Return(og.Meta{Title: "Lamps", Robots: og.HiddenRobots})
	s := &Service{StaticFS: fstest.MapFS{}, HTMLContent: "<html><head><title>shell</title></head></html>", OGResolver: resolver}
	for _, setup := range s.getAllSPARoutes() {
		setup(h.App)
	}

	// when
	resp := h.NewRequest(http.MethodGet, "/users/abc").DoResponse()
	body, err := io.ReadAll(resp.Body)

	// then
	require.NoError(t, err)
	assert.Contains(t, string(body), "<title>Lamps</title>")
	assert.Equal(t, og.HiddenRobots, resp.Header.Get("X-Robots-Tag"))
}

func newReadLimits(t *testing.T, h *testutil.Harness, perMinute int) (*middleware.RateLimiter, *dronebl.Checker) {
	t.Helper()

	cacheMgr := cache.NewManager(engines.NewInMemory(1 << 20))
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().GetInt(mock.Anything, config.SettingReadsPerMinute).Return(perMinute).Maybe()
	siteSettings.EXPECT().GetInt(mock.Anything, mock.Anything).Return(0).Maybe()
	siteSettings.EXPECT().GetBool(mock.Anything, mock.Anything).Return(false).Maybe()
	siteSettings.EXPECT().Get(mock.Anything, mock.Anything).Return("").Maybe()
	h.AuthzService.EXPECT().Can(mock.Anything, mock.Anything, mock.Anything).Return(false).Maybe()

	return middleware.NewRateLimiter(cacheMgr, siteSettings), dronebl.New(siteSettings, cacheMgr, nil, feed.New(siteSettings, cacheMgr), h.AuthzService)
}

func newStoryPagesService(t *testing.T, h *testutil.Harness, perMinute int) (*Service, *og.MockResolver) {
	t.Helper()

	limiter, crawlers := newReadLimits(t, h, perMinute)
	resolver := og.NewMockResolver(t)

	return &Service{
		StaticFS:       fstest.MapFS{},
		HTMLContent:    "<html><head><title>shell</title></head></html>",
		OGResolver:     resolver,
		AuthService:    h.AuthService,
		RateLimiter:    limiter,
		CrawlerChecker: crawlers,
	}, resolver
}

func TestStaticController_SPA_WithholdsTheStoryMetaPastTheReadingLimit(t *testing.T) {
	h := testutil.NewHarness(t)
	s, resolver := newStoryPagesService(t, h, 1)
	story := "/stories/" + uuid.NewString()
	chapter := story + "/chapters/3"
	resolver.EXPECT().Resolve(mock.Anything, story).Return(og.Meta{Title: "Lamps"})
	resolver.EXPECT().Withheld(mock.Anything, chapter).Return(og.Meta{Title: "fanfiction.moe"})
	for _, setup := range s.getAllSPARoutes() {
		setup(h.App)
	}

	first := h.NewRequest(http.MethodGet, story).DoResponse()
	firstBody, firstErr := io.ReadAll(first.Body)
	second := h.NewRequest(http.MethodGet, chapter).DoResponse()
	secondBody, secondErr := io.ReadAll(second.Body)

	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, http.StatusOK, first.StatusCode)
	assert.Contains(t, string(firstBody), "<title>Lamps</title>")
	assert.Equal(t, http.StatusOK, second.StatusCode)
	assert.Contains(t, string(secondBody), "<title>fanfiction.moe</title>")
}

func TestStaticController_SPA_OtherPagesUnderAStoryNeverShowItsMetaAndAreNotCounted(t *testing.T) {
	h := testutil.NewHarness(t)
	s, resolver := newStoryPagesService(t, h, 1)
	story := "/stories/" + uuid.NewString()
	others := []string{"/stories/new", "/stories/import", story + "/edit", story + "/chapters/new", story + "/chapters/2/edit", story + "/anything", "/stories/abc"}
	for _, other := range others {
		resolver.EXPECT().Withheld(mock.Anything, other).Return(og.Meta{Title: "fanfiction.moe"})
	}
	resolver.EXPECT().Resolve(mock.Anything, story).Return(og.Meta{Title: "Lamps"})
	for _, setup := range s.getAllSPARoutes() {
		setup(h.App)
	}

	for _, other := range others {
		otherResp := h.NewRequest(http.MethodGet, other).DoResponse()
		otherBody, otherErr := io.ReadAll(otherResp.Body)
		require.NoError(t, otherErr)
		assert.Contains(t, string(otherBody), "<title>fanfiction.moe</title>", other)
	}
	resp := h.NewRequest(http.MethodGet, story).DoResponse()
	body, err := io.ReadAll(resp.Body)

	require.NoError(t, err)
	assert.Contains(t, string(body), "<title>Lamps</title>")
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
			resolver := og.NewMockResolver(t)
			resolver.EXPECT().Resolve(mock.Anything, tc.path).Return(og.Meta{})
			s := &Service{
				StaticFS:    fstest.MapFS{},
				HTMLContent: "<html>shell</html>",
				OGResolver:  resolver,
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
