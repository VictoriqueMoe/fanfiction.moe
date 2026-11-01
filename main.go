package main

import (
	"os"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/telemetry"
	"fanfiction.moe/internal/utils"
)

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	logger.Init(config.SettingLogLevel.Default)
	defer telemetry.Shutdown()
	defer telemetry.ShutdownProfiling()

	logger.Log.Info().
		Str("db_host", config.Cfg.Postgres.Host).
		Str("db_name", config.Cfg.Postgres.DB).
		Msg("starting")

	app, cleanup := initServer()
	defer cleanup()

	if err := startInternalServer(config.Cfg.InternalAddr); err != nil {
		logger.Log.Err(err).Msg("internal server error")
		return err
	}

	logger.Log.Info().Str("addr", config.Cfg.InternalAddr).Msg("starting internal server")
	logger.Log.Info().Str("addr", config.Cfg.ListenAddr).Msg("starting server")

	err := utils.StartServerWithGracefulShutdown(app, config.Cfg.ListenAddr)
	if err != nil {
		logger.Log.Err(err).Msg("server error")
	}

	return err
}
