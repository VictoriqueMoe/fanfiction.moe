package main

import (
	"context"
	"runtime/pprof"
	"sync"
	"time"

	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/sitemap"
	"fanfiction.moe/internal/storage"
	storageengines "fanfiction.moe/internal/storage/engines"
	"fanfiction.moe/internal/telemetry"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

const (
	uploadStagingMaxAge = 6 * time.Hour
	auditLogRetention   = 400 * 24 * time.Hour
	reportRetention     = 400 * 24 * time.Hour
)

func registerListeners(settingsSvc settings.Service, app *fiber.App, svc *services) func(ctx context.Context) {
	jobs, stopJobs := context.WithCancel(context.Background())
	wg := new(sync.WaitGroup)

	subscribeToSettingsEvents(settingsSvc, app, svc)
	registerValidators(settingsSvc, svc)

	registerBackfill(jobs, svc, wg)

	scheduleJob(jobs, wg, "clean expired sessions", "cleaned expired sessions", 24*time.Hour, func(ctx context.Context) (int, error) {
		return svc.repos.Session.CleanExpired(ctx)
	})
	scheduleJob(jobs, wg, "clean expired password reset tokens", "cleaned expired password reset tokens", 24*time.Hour, func(ctx context.Context) (int, error) {
		return svc.repos.PasswordReset.CleanExpired(ctx)
	})
	scheduleJob(jobs, wg, "clean expired email verifications", "cleaned expired email verifications", 24*time.Hour, func(ctx context.Context) (int, error) {
		return svc.repos.EmailVerification.CleanExpired(ctx)
	})
	scheduleJob(jobs, wg, "clean expired two-factor challenges", "cleaned expired two-factor challenges", time.Hour, func(ctx context.Context) (int, error) {
		return svc.repos.TwoFactor.CleanExpiredChallenges(ctx)
	})
	scheduleJob(jobs, wg, "clean expired trusted devices", "cleaned expired trusted devices", 24*time.Hour, func(ctx context.Context) (int, error) {
		return svc.repos.TwoFactor.CleanExpiredTrustedDevices(ctx)
	})
	scheduleJob(jobs, wg, "refresh crawler ranges", "refreshed crawler ranges", 24*time.Hour, svc.crawlerFeeds.Refresh)
	scheduleJob(jobs, wg, "sync outside title lists", "synced outside title lists", 24*time.Hour, svc.listed.SyncTitleLists)
	scheduleJob(jobs, wg, "fetch queued outside titles", "fetched queued outside titles", time.Minute, svc.listed.FetchQueued)
	scheduleJob(jobs, wg, "fold duplicate fandoms", "folded hand-added fandoms into their listed fandoms", 24*time.Hour, svc.listed.FoldDuplicateFandoms)
	scheduleJob(jobs, wg, "split mixed fandoms", "split fandoms that held separate series", 24*time.Hour, svc.listed.SplitMixedFandoms)
	scheduleJob(jobs, wg, "prune story view dedupe rows", "pruned story view dedupe rows", time.Hour, func(ctx context.Context) (int, error) {
		pruned, err := svc.fanfic.PruneViews(ctx)
		return int(pruned), err
	})
	scheduleJob(jobs, wg, "expire unsaved story pictures", "deleted story pictures left unsaved for a day", time.Hour, svc.fanfic.ExpireUnusedImages)
	scheduleJob(jobs, wg, "prune old notifications", "pruned old notifications", 24*time.Hour, svc.notification.PruneOld)
	scheduleJob(jobs, wg, "prune old audit log", "pruned old audit log", 24*time.Hour, func(ctx context.Context) (int, error) {
		return svc.repos.AuditLog.DeleteCreatedBefore(ctx, time.Now().Add(-auditLogRetention))
	})
	scheduleJob(jobs, wg, "prune old reports", "pruned reports dealt with long ago", 24*time.Hour, func(ctx context.Context) (int, error) {
		return svc.repos.Report.DeleteResolvedBefore(ctx, time.Now().Add(-reportRetention))
	})
	scheduleJob(jobs, wg, "clean upload staging", "cleaned upload staging", time.Hour, func(context.Context) (int, error) {
		return svc.upload.CleanStaging(uploadStagingMaxAge)
	})
	scheduleJob(jobs, wg, "clean orphaned uploads", "cleaned orphaned upload files", 24*time.Hour, func(ctx context.Context) (int, error) {
		return upload.CleanOrphanedFiles(ctx, svc.repos.Upload, svc.repos.StoredFile, svc.storage)
	})
	scheduleJob(jobs, wg, "flush local fallback uploads", "flushed local fallback uploads to the active storage backend", 5*time.Minute, svc.storage.FlushFallback)

	return func(ctx context.Context) {
		stopJobs()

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

func registerBackfill(jobs context.Context, svc *services, wg *sync.WaitGroup) {
	for _, kind := range model.ExternalKinds {
		scheduleJob(jobs, wg, "fill in outside titles: "+string(kind), "filled in outside titles: "+string(kind), time.Minute, func(ctx context.Context) (int, error) {
			return svc.backfill.Fill(ctx, kind)
		})
	}
}

func scheduleJob(ctx context.Context, wg *sync.WaitGroup, name string, successMsg string, interval time.Duration, fn func(ctx context.Context) (int, error)) {
	logger.Log.Info().Str("interval", interval.String()).Msgf("registered job: %s", name)
	jobInterval.WithLabelValues(name).Set(interval.Seconds())

	wg.Go(func() {
		pprof.Do(ctx, pprof.Labels("job", name), func(ctx context.Context) {
			runJob(ctx, name, successMsg, fn)

			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					runJob(ctx, name, successMsg, fn)
				}
			}
		})
	})
}

func runJob(ctx context.Context, name string, successMsg string, fn func(ctx context.Context) (int, error)) {
	ctx, span := otel.Tracer(jobTracerName).Start(ctx, "job "+name)
	defer span.End()

	started := time.Now()
	jobRunningSince.WithLabelValues(name).Set(float64(started.Unix()))

	n, err := fn(ctx)

	took := time.Since(started)
	jobRunningSince.WithLabelValues(name).Set(0)
	jobDuration.WithLabelValues(name).Observe(took.Seconds())
	jobItems.WithLabelValues(name).Add(float64(n))
	span.SetAttributes(attribute.Int("job.items", n))

	if err != nil {
		jobRuns.WithLabelValues(name, "error").Inc()
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		logger.Ctx(ctx).Error().Err(err).Int("count", n).Dur("took", took).Msgf("%s failed", name)

		return
	}

	jobRuns.WithLabelValues(name, "ok").Inc()
	jobLastSuccess.WithLabelValues(name).SetToCurrentTime()
	if n > 0 {
		logger.Ctx(ctx).Debug().Int("count", n).Dur("took", took).Msg(successMsg)
	}
}

func registerValidators(settingsSvc settings.Service, svc *services) {
	settingsSvc.RegisterValidator(config.SettingCrawlerFeeds, feed.Validator(svc.crawlerFeeds))
	settingsSvc.RegisterValidator(config.SettingAppSigningKey, sitemap.SigningKeyValidator)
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
	settingsSvc.Subscribe(db.RetrySettingsListener{})
	settingsSvc.Subscribe(svc.crawlerFeeds)
	settingsSvc.Subscribe(svc.push)
	settingsSvc.Subscribe(listed.NewSettingsListener(svc.listed))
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
