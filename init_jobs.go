package main

import (
	"context"
	"sync"

	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/telemetry"

	"github.com/gofiber/fiber/v3"
)

func registerListeners(settingsSvc settings.Service, app *fiber.App, svc *services) func(ctx context.Context) {
	stop := make(chan struct{})
	wg := new(sync.WaitGroup)

	subscribeToSettingsEvents(settingsSvc, app, svc)
	registerValidators(settingsSvc)

	return func(ctx context.Context) {
		close(stop)

		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()

		select {
		case <-done:
			logger.Ctx(ctx).Info().Msg("background jobs stopped")
		case <-ctx.Done():
			logger.Ctx(ctx).Warn().Msg("background jobs did not stop in time")
		}
	}
}

func registerValidators(settingsSvc settings.Service) {
	settingsSvc.RegisterValidator(config.SettingValkeyURL, func(ctx context.Context, value string) error {
		if err := engines.ProbeURL(ctx, value); err != nil {
			return &settings.RejectedError{Err: err}
		}

		return nil
	})
}

func subscribeToSettingsEvents(settingsSvc settings.Service, app *fiber.App, svc *services) {
	settingsSvc.Subscribe(logger.NewSettingsListener())
	settingsSvc.Subscribe(telemetry.NewSettingsListener())
	settingsSvc.Subscribe(telemetry.NewProfilingSettingsListener())
	settingsSvc.Subscribe(middleware.NewBodyLimitListener(app))

	for _, candidate := range svc.cache.Engines() {
		if listener, ok := candidate.(settings.Listener); ok {
			settingsSvc.Subscribe(listener)
		}
	}
}
