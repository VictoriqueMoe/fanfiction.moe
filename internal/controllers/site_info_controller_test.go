package controllers

import (
	"net/http"
	"testing"

	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/siteinfo"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSiteInfo_OK(t *testing.T) {
	// given
	h := testutil.NewHarness(t)
	emailSvc := email.NewMockService(t)
	emailSvc.EXPECT().Enabled(mock.Anything).Return(false).Maybe()
	h.SettingsService.EXPECT().Get(mock.Anything, mock.Anything).Return("").Maybe()
	h.SettingsService.EXPECT().GetBool(mock.Anything, mock.Anything).Return(false).Maybe()
	s := &Service{SiteInfoService: siteinfo.NewService(h.SettingsService, emailSvc, nil)}
	for _, setup := range s.getAllSiteInfoRoutes() {
		setup(h.App)
	}

	// when
	status, body := h.NewRequest("GET", "/site-info").Do()

	// then
	require.Equal(t, http.StatusOK, status)
	got := testutil.UnmarshalJSON[dto.SiteInfoResponse](t, body)
	assert.False(t, got.MaintenanceMode)
}
