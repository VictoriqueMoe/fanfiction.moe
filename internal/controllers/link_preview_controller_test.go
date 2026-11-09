package controllers

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/linkpreview"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	testLinkPreviewLimit = 3
)

func newLinkPreviewHarness(t *testing.T) (*testutil.Harness, *linkpreview.MockService) {
	h := testutil.NewHarness(t)
	previews := linkpreview.NewMockService(t)
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingRateLimitLinkPreviews).Return(testLinkPreviewLimit).Maybe()

	s := &Service{
		LinkPreviewService: previews,
		SessionManager:     h.SessionManager,
		AuthService:        h.AuthService,
		AuthzService:       h.AuthzService,
		RateLimiter:        middleware.NewRateLimiter(cache.NewManager(engines.NewInMemory(0)), settingsSvc),
	}
	for _, setup := range s.getAllLinkPreviewRoutes() {
		setup(h.App)
	}

	return h, previews
}

func TestLinkPreview_ABusyFetcherIsAServiceUnavailable(t *testing.T) {
	// given
	h, previews := newLinkPreviewHarness(t)
	target := "https://example.com/gosick"
	previews.EXPECT().Resolve(mock.Anything, target).Return(dto.LinkPreviewResponse{}, linkpreview.ErrBusy).Once()

	// when
	status, body := h.NewRequest(http.MethodGet, "/link-preview?url="+url.QueryEscape(target)).Do()

	// then
	require.Equal(t, http.StatusServiceUnavailable, status)
	assert.Contains(t, string(body), "try again shortly")
}

func TestLinkPreview_RateLimitByClientIP(t *testing.T) {
	// given
	h, previews := newLinkPreviewHarness(t)
	target := "https://example.com/gosick"
	path := "/link-preview?url=" + url.QueryEscape(target)
	previews.EXPECT().Resolve(mock.Anything, target).
		Return(dto.LinkPreviewResponse{URL: target, Type: "link"}, nil).
		Times(testLinkPreviewLimit)

	// when
	allowedStatuses := make([]int, 0, testLinkPreviewLimit)
	for range testLinkPreviewLimit {
		status, _ := h.NewRequest(http.MethodGet, path).Do()
		allowedStatuses = append(allowedStatuses, status)
	}
	overflow := h.NewRequest(http.MethodGet, path).DoResponse()

	// then the request over the limit never reaches the service
	for _, status := range allowedStatuses {
		assert.Equal(t, http.StatusOK, status)
	}
	require.Equal(t, http.StatusTooManyRequests, overflow.StatusCode)

	retryAfter, err := strconv.Atoi(overflow.Header.Get("Retry-After"))
	require.NoError(t, err)
	assert.Positive(t, retryAfter)
	assert.LessOrEqual(t, retryAfter, 60)

	body, err := io.ReadAll(overflow.Body)
	require.NoError(t, err)
	assert.JSONEq(t, `{"error":"too many requests, please try again later"}`, string(body))
}
