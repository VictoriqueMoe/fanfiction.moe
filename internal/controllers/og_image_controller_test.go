package controllers

import (
	"io"
	"net/http"
	"testing"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/og"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestOGImageController_ServesAStoryCardAsJPEGAndHidesTheRest(t *testing.T) {
	// given a public story without a cover and a members-only one
	h := testutil.NewHarness(t)
	fanfics := repository.NewMockFanficRepository(t)
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe").Maybe()
	public := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Title: "Lamps", Rating: "general", Status: "complete", Visibility: "public", Author: model.UserSummary{Username: "marginalia"}}}
	hidden := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Title: "Ladders", Rating: "general", Status: "complete", Visibility: "registered"}}
	fanfics.EXPECT().GetByID(mock.Anything, public.ID).Return(public, nil)
	fanfics.EXPECT().GetByID(mock.Anything, hidden.ID).Return(hidden, nil)
	images, err := og.NewImageService(fanfics, repository.NewMockCharacterRepository(t), repository.NewMockSeriesRepository(t), repository.NewMockCategoryRepository(t), storage.NewMockService(t), siteSettings, cache.NewManager(engines.NewInMemory(8<<20)))
	require.NoError(t, err)
	limiter, crawlers := newReadLimits(t, h, 0)
	s := &Service{OGImageService: images, AuthService: h.AuthService, RateLimiter: limiter, CrawlerChecker: crawlers}
	for _, setup := range s.getAllOGImageRoutes() {
		setup(h.App)
	}

	// when
	card := h.NewRequest(http.MethodGet, "/og-image/stories/"+public.ID.String()+".jpg").DoResponse()
	body, readErr := io.ReadAll(card.Body)
	missing := h.NewRequest(http.MethodGet, "/og-image/stories/"+hidden.ID.String()+".jpg").DoResponse()

	// then
	require.NoError(t, readErr)
	assert.Equal(t, http.StatusOK, card.StatusCode)
	assert.Equal(t, "image/jpeg", card.Header.Get("Content-Type"))
	assert.Equal(t, []byte{0xff, 0xd8}, body[:2])
	assert.Equal(t, http.StatusNotFound, missing.StatusCode)
}

func TestOGImageController_AStoryCardCountsAsARead(t *testing.T) {
	h := testutil.NewHarness(t)
	fanfics := repository.NewMockFanficRepository(t)
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe").Maybe()
	public := &model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Title: "Lamps", Rating: "general", Status: "complete", Visibility: "public", Author: model.UserSummary{Username: "marginalia"}}}
	fanfics.EXPECT().GetByID(mock.Anything, public.ID).Return(public, nil).Once()
	images, err := og.NewImageService(fanfics, repository.NewMockCharacterRepository(t), repository.NewMockSeriesRepository(t), repository.NewMockCategoryRepository(t), storage.NewMockService(t), siteSettings, cache.NewManager(engines.NewInMemory(8<<20)))
	require.NoError(t, err)
	limiter, crawlers := newReadLimits(t, h, 1)
	s := &Service{OGImageService: images, AuthService: h.AuthService, RateLimiter: limiter, CrawlerChecker: crawlers}
	for _, setup := range s.getAllOGImageRoutes() {
		setup(h.App)
	}

	first := h.NewRequest(http.MethodGet, "/og-image/stories/"+public.ID.String()+".jpg").DoResponse()
	second := h.NewRequest(http.MethodGet, "/og-image/stories/"+public.ID.String()+".jpg").DoResponse()

	assert.Equal(t, http.StatusOK, first.StatusCode)
	assert.Equal(t, http.StatusTooManyRequests, second.StatusCode)
}
