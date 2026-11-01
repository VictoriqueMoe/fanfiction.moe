package main

import (
	"context"
	"io/fs"
	"strings"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/health"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/siteinfo"
)

const (
	baseURLPlaceholder = "__BASE_URL__"
)

func initServices(repos *repository.Repositories, settingsSvc settings.Service, cacheManager *cache.Manager) *services {
	initCache(cacheManager, settingsSvc)

	htmlBytes, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to read index.html from embedded files")
	}

	baseURL := settingsSvc.Get(context.Background(), config.SettingBaseURL)

	healthSvc, err := health.NewService(repos.DB(), config.Version, settingsSvc, cacheManager)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to init health checks")
	}

	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to create static sub-filesystem")
	}

	siteInfoSvc := siteinfo.NewService(settingsSvc, cacheManager)

	return &services{
		settings:    settingsSvc,
		cache:       cacheManager,
		health:      healthSvc,
		siteInfo:    siteInfoSvc,
		staticFS:    staticFS,
		htmlContent: strings.ReplaceAll(string(htmlBytes), baseURLPlaceholder, baseURL),
	}
}

func initCache(manager *cache.Manager, settingsSvc settings.Service) {
	url := settingsSvc.Get(context.Background(), config.SettingValkeyURL)
	maxMB := settingsSvc.GetInt(context.Background(), config.SettingCacheInMemoryMaxMB)

	for _, candidate := range manager.Engines() {
		if resizable, ok := candidate.(interface{ ResizeMB(int) }); ok {
			resizable.ResizeMB(maxMB)
		}

		configurable, ok := candidate.(interface{ Reconfigure(string) error })
		if !ok {
			continue
		}

		if err := configurable.Reconfigure(url); err != nil {
			logger.Log.Warn().Err(err).Str("engine", candidate.Name()).Msg("cache engine reconfigure failed at startup")
		}
	}
}
