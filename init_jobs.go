package main

import (
	"context"
	"runtime/pprof"
	"sync"
	"time"

	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"
	storageengines "fanfiction.moe/internal/storage/engines"
	"fanfiction.moe/internal/telemetry"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
)

const (
	uploadStagingMaxAge = 6 * time.Hour
	auditLogRetention   = 400 * 24 * time.Hour
)

func registerListeners(settingsSvc settings.Service, app *fiber.App, svc *services) func(ctx context.Context) {
	stop := make(chan struct{})
	wg := new(sync.WaitGroup)

	subscribeToSettingsEvents(settingsSvc, app, svc)
	registerValidators(settingsSvc, svc)

	scheduleJob(stop, wg, "clean expired sessions", "cleaned expired sessions", 24*time.Hour, func() (int, error) {
		return svc.repos.Session.CleanExpired(context.Background())
	})
	scheduleJob(stop, wg, "clean expired password reset tokens", "cleaned expired password reset tokens", 24*time.Hour, func() (int, error) {
		return svc.repos.PasswordReset.CleanExpired(context.Background())
	})
	scheduleJob(stop, wg, "clean expired email verifications", "cleaned expired email verifications", 24*time.Hour, func() (int, error) {
		return svc.repos.EmailVerification.CleanExpired(context.Background())
	})
	scheduleJob(stop, wg, "clean expired two-factor challenges", "cleaned expired two-factor challenges", time.Hour, func() (int, error) {
		return svc.repos.TwoFactor.CleanExpiredChallenges(context.Background())
	})
	scheduleJob(stop, wg, "clean expired trusted devices", "cleaned expired trusted devices", 24*time.Hour, func() (int, error) {
		return svc.repos.TwoFactor.CleanExpiredTrustedDevices(context.Background())
	})
	scheduleJob(stop, wg, "refresh crawler ranges", "refreshed crawler ranges", 24*time.Hour, func() (int, error) {
		return svc.crawlerFeeds.Refresh(context.Background())
	})
	scheduleJob(stop, wg, "sync outside title lists", "synced outside title lists", 24*time.Hour, func() (int, error) {
		return svc.external.SyncTitleLists(context.Background())
	})
	wg.Go(func() {
		svc.listed.RunFetcher(stop)
	})
	scheduleJob(stop, wg, "prune story view dedupe rows", "pruned story view dedupe rows", time.Hour, func() (int, error) {
		pruned, err := svc.fanfic.PruneViews(context.Background())
		return int(pruned), err
	})
	scheduleJob(stop, wg, "prune old notifications", "pruned old notifications", 24*time.Hour, func() (int, error) {
		return svc.notification.PruneOld(context.Background())
	})
	scheduleJob(stop, wg, "prune old audit log", "pruned old audit log", 24*time.Hour, func() (int, error) {
		return svc.repos.AuditLog.DeleteCreatedBefore(context.Background(), time.Now().Add(-auditLogRetention))
	})
	scheduleJob(stop, wg, "prune old reports", "pruned reports dealt with long ago", 24*time.Hour, func() (int, error) {
		return svc.repos.Report.DeleteResolvedBefore(context.Background(), time.Now().Add(-auditLogRetention))
	})
	scheduleJob(stop, wg, "clean upload staging", "cleaned upload staging", time.Hour, func() (int, error) {
		return svc.upload.CleanStaging(uploadStagingMaxAge)
	})
	scheduleJob(stop, wg, "clean orphaned uploads", "cleaned orphaned upload files", 24*time.Hour, func() (int, error) {
		return upload.CleanOrphanedFiles(context.Background(), svc.repos.Upload, svc.repos.StoredFile, svc.storage)
	})
	scheduleJob(stop, wg, "flush local fallback uploads", "flushed local fallback uploads to the active storage backend", 5*time.Minute, func() (int, error) {
		return svc.storage.FlushFallback(context.Background())
	})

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

func scheduleJob(stop <-chan struct{}, wg *sync.WaitGroup, name string, successMsg string, interval time.Duration, fn func() (int, error)) {
	logger.Log.Info().Str("interval", interval.String()).Msgf("registered job: %s", name)
	wg.Go(func() {
		pprof.Do(context.Background(), pprof.Labels("job", name), func(context.Context) {
			run := func() {
				n, err := fn()
				if err != nil {
					logger.Log.Error().Err(err).Msgf("%s failed", name)
					return
				}
				if n > 0 {
					logger.Log.Info().Int("count", n).Msg(successMsg)
				}
			}
			run()

			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				select {
				case <-stop:
					return
				case <-ticker.C:
					run()
				}
			}
		})
	})
}

func registerValidators(settingsSvc settings.Service, svc *services) {
	settingsSvc.RegisterValidator(config.SettingCrawlerFeeds, feed.Validator(svc.crawlerFeeds))
	settingsSvc.RegisterValidator(config.SettingValkeyURL, func(ctx context.Context, value string) error {
		if err := engines.ProbeURL(ctx, value); err != nil {
			return &settings.RejectedError{Err: err}
		}

		return nil
	})
	settingsSvc.RegisterBatchValidator(storage.SettingsValidator(svc.repos.StoredFile, storageengines.ProbeS3))
}

func subscribeToSettingsEvents(settingsSvc settings.Service, app *fiber.App, svc *services) {
	settingsSvc.Subscribe(logger.NewSettingsListener())
	settingsSvc.Subscribe(telemetry.NewSettingsListener())
	settingsSvc.Subscribe(telemetry.NewProfilingSettingsListener())
	settingsSvc.Subscribe(middleware.NewBodyLimitListener(app))
	settingsSvc.Subscribe(svc.crawlerFeeds)
	settingsSvc.SubscribeBatch(svc.email)

	for _, candidate := range svc.cache.Engines() {
		if listener, ok := candidate.(settings.Listener); ok {
			settingsSvc.Subscribe(listener)
		}
	}

	for _, candidate := range svc.storageEngines {
		if listener, ok := candidate.(settings.BatchListener); ok {
			settingsSvc.SubscribeBatch(listener)
		}
	}
}
