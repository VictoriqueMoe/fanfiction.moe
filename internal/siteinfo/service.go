package siteinfo

import (
	"context"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/settings"

	"golang.org/x/sync/singleflight"
)

type (
	Service interface {
		Get(ctx context.Context) (dto.SiteInfoResponse, error)
	}

	service struct {
		settingsSvc settings.Service
		emailSvc    email.Service
		cache       *cache.Manager
		group       singleflight.Group
	}
)

func NewService(
	settingsSvc settings.Service,
	emailSvc email.Service,
	cacheManager *cache.Manager,
) Service {
	cacheManager.Invalidates(
		cache.SiteInfo,
		cache.Setting,
	)

	return &service{
		settingsSvc: settingsSvc,
		emailSvc:    emailSvc,
		cache:       cacheManager,
	}
}

func (s *service) Get(ctx context.Context) (dto.SiteInfoResponse, error) {
	key := cache.SiteInfo.Key()

	load := func(ctx context.Context) (dto.SiteInfoResponse, error) {
		result, err, _ := s.group.Do(key.String(), func() (any, error) {
			return s.build(context.WithoutCancel(ctx))
		})
		if err != nil {
			return dto.SiteInfoResponse{}, err
		}

		return result.(dto.SiteInfoResponse), nil
	}

	info, err := s.cache.Load(ctx, key, load)
	if err != nil {
		return dto.SiteInfoResponse{}, err
	}

	info.Version = config.Version

	return info, nil
}

func (s *service) build(ctx context.Context) (dto.SiteInfoResponse, error) {
	return dto.SiteInfoResponse{
		SiteName:           s.settingsSvc.Get(ctx, config.SettingSiteName),
		SiteDescription:    s.settingsSvc.Get(ctx, config.SettingSiteDescription),
		RegistrationType:   s.settingsSvc.Get(ctx, config.SettingRegistrationType),
		DefaultTheme:       s.settingsSvc.Get(ctx, config.SettingDefaultTheme),
		MaintenanceMode:    s.settingsSvc.GetBool(ctx, config.SettingMaintenanceMode),
		MaintenanceTitle:   s.settingsSvc.Get(ctx, config.SettingMaintenanceTitle),
		MaintenanceMessage: s.settingsSvc.Get(ctx, config.SettingMaintenanceMessage),
		AnnouncementBanner: s.settingsSvc.Get(ctx, config.SettingAnnouncementBanner),
		TurnstileEnabled:   s.settingsSvc.GetBool(ctx, config.SettingTurnstileEnabled),
		TurnstileSiteKey:   s.settingsSvc.Get(ctx, config.SettingTurnstileSiteKey),
		EmailEnabled:       s.emailSvc.Enabled(ctx),
		MaxAttachments:     s.settingsSvc.GetInt(ctx, config.SettingMaxAttachments),
		MaxImageSize:       s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize),
		AppLatestVersion:   s.settingsSvc.Get(ctx, config.SettingAppLatestVersion),
		AppMinimumVersion:  s.settingsSvc.Get(ctx, config.SettingAppMinimumVersion),
		AppDownloadURL:     s.settingsSvc.Get(ctx, config.SettingAppDownloadURL),
		Version:            config.Version,
	}, nil
}
