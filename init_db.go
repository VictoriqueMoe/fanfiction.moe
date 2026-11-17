package main

import (
	"context"
	"os"
	"time"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/store"
	"fanfiction.moe/internal/telemetry"
)

const (
	serviceName = "fanfiction-moe"
)

func initDatabase(cacheMgr *cache.Manager) (*repository.Repositories, settings.Service) {
	if err := telemetry.Init(
		context.Background(),
		serviceName,
		config.Version,
		"",
	); err != nil {
		logger.Log.Warn().Err(err).Msg("otel init failed; traces disabled")
	}

	database, err := db.Open(config.Cfg.PostgresDSN())
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to open database")
	}

	db.RegisterStatsCollector(database)

	if err := db.Migrate(database); err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to run migrations")
	}

	repos := store.New(database, cacheMgr)

	settingsSvc := settings.NewService(repos.Settings)
	if err := settingsSvc.Refresh(context.Background()); err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to load settings")
	}

	logger.Init(settingsSvc.Get(context.Background(), config.SettingLogLevel))
	db.SetRetryInterval(time.Duration(settingsSvc.GetInt(context.Background(), config.SettingRetryIntervalSecs)) * time.Second)

	if err := telemetry.Apply(settingsSvc.Get(context.Background(), config.SettingOTLPEndpoint)); err != nil {
		logger.Log.Warn().Err(err).Msg("otel apply failed")
	}

	hostname, _ := os.Hostname()
	if err := telemetry.InitProfiling(
		serviceName,
		hostname,
		settingsSvc.Get(context.Background(), config.SettingPyroscopeURL),
	); err != nil {
		logger.Log.Warn().Err(err).Msg("pyroscope init failed; profiling disabled")
	}

	return repos, settingsSvc
}
