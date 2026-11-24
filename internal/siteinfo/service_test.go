package siteinfo

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	emailEnabledKey config.SiteSettingKey = "test_email_enabled"
)

func newTestService(t *testing.T, stringValues map[config.SiteSettingKey]string, boolValues map[config.SiteSettingKey]bool) Service {
	t.Helper()

	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingMaxAttachments).Return(3).Maybe()
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingMaxImageSize).Return(5 << 20).Maybe()
	settingsSvc.EXPECT().
		Get(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, def *config.SiteSettingDef) string {
			return stringValues[def.Key]
		}).
		Maybe()
	settingsSvc.EXPECT().
		GetBool(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, def *config.SiteSettingDef) bool {
			return boolValues[def.Key]
		}).
		Maybe()

	emailSvc := email.NewMockService(t)
	emailSvc.EXPECT().Enabled(mock.Anything).Return(boolValues[emailEnabledKey]).Maybe()

	return NewService(settingsSvc, emailSvc, nil)
}

func TestGet_ExposesThePublicSettings(t *testing.T) {
	// given
	svc := newTestService(t, map[config.SiteSettingKey]string{
		config.SettingSiteName.Key:           "fanfiction.moe",
		config.SettingSiteDescription.Key:    "an archive",
		config.SettingRegistrationType.Key:   "invite",
		config.SettingDefaultTheme.Key:       "system",
		config.SettingMaintenanceTitle.Key:   "back soon",
		config.SettingMaintenanceMessage.Key: "upgrading",
		config.SettingTurnstileSiteKey.Key:   "0x4AAAA-site-key",
	}, map[config.SiteSettingKey]bool{
		config.SettingMaintenanceMode.Key:  true,
		config.SettingTurnstileEnabled.Key: true,
		emailEnabledKey:                    true,
	})

	// when
	got, err := svc.Get(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, "fanfiction.moe", got.SiteName)
	assert.Equal(t, "an archive", got.SiteDescription)
	assert.Equal(t, "invite", got.RegistrationType)
	assert.Equal(t, "system", got.DefaultTheme)
	assert.True(t, got.MaintenanceMode)
	assert.Equal(t, "back soon", got.MaintenanceTitle)
	assert.Equal(t, "upgrading", got.MaintenanceMessage)
	assert.True(t, got.TurnstileEnabled)
	assert.Equal(t, "0x4AAAA-site-key", got.TurnstileSiteKey)
	assert.True(t, got.EmailEnabled)
	assert.Equal(t, 3, got.MaxAttachments)
	assert.Equal(t, 5<<20, got.MaxImageSize)
	assert.Equal(t, config.Version, got.Version)
}

func TestGet_LeaksNoSecretSetting(t *testing.T) {
	// given
	sentinels := make(map[config.SiteSettingKey]string)
	for _, def := range config.AllSiteSettings {
		if def.Secret {
			sentinels[def.Key] = fmt.Sprintf("LEAKED-SENTINEL-%s", def.Key)
		}
	}
	require.Contains(t, sentinels, config.SettingValkeyURL.Key)

	svc := newTestService(t, sentinels, nil)

	// when
	info, err := svc.Get(t.Context())
	require.NoError(t, err)

	raw, err := json.Marshal(info)
	require.NoError(t, err)

	// then
	body := string(raw)
	for key, sentinel := range sentinels {
		assert.NotContains(t, body, sentinel, "secret setting %s reached the public site-info payload", key)
		assert.NotContains(t, body, string(key), "secret setting key %s reached the public site-info payload", key)
	}
}

func TestGet_RebuildsOnlyAfterASettingIsInvalidated(t *testing.T) {
	// given
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe").Times(2)
	settingsSvc.EXPECT().Get(mock.Anything, mock.Anything).Return("").Maybe()
	settingsSvc.EXPECT().GetBool(mock.Anything, mock.Anything).Return(false).Maybe()
	settingsSvc.EXPECT().GetInt(mock.Anything, mock.Anything).Return(0).Maybe()

	emailSvc := email.NewMockService(t)
	emailSvc.EXPECT().Enabled(mock.Anything).Return(false).Maybe()

	manager := cache.NewManager(engines.NewInMemory(0))
	svc := NewService(settingsSvc, emailSvc, manager)

	// when
	_, firstErr := svc.Get(t.Context())
	_, secondErr := svc.Get(t.Context())
	delErr := manager.Del(t.Context(), cache.Setting.Key(string(config.SettingSiteName.Key)))
	_, thirdErr := svc.Get(t.Context())

	// then the second read came from the cache and the third rebuilt after the setting changed
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	require.NoError(t, delErr)
	require.NoError(t, thirdErr)
}
