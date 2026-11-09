package listed

import (
	"context"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
)

type (
	SettingsListener struct {
		listed Service
	}
)

func NewSettingsListener(listedSvc Service) *SettingsListener {
	return &SettingsListener{listed: listedSvc}
}

func (l *SettingsListener) OnSettingChanged(key config.SiteSettingKey, value string) {
	if key != config.SettingComicVineAPIKey.Key || value == "" {
		return
	}

	go func() {
		ctx := context.Background()
		if _, err := l.listed.SyncTitleLists(ctx); err != nil {
			logger.Ctx(ctx).Error().Err(err).Msg("title list sync after saving the comic vine key failed")
		}
	}()
}
