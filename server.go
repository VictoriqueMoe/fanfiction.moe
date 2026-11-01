package main

import (
	"cmp"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers"
	"fanfiction.moe/internal/health"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/routes"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/siteinfo"

	"github.com/gofiber/fiber/v3"
)

type (
	services struct {
		settings    settings.Service
		cache       *cache.Manager
		health      health.Service
		siteInfo    siteinfo.Service
		staticFS    fs.FS
		htmlContent string
	}
)

const (
	drainTimeout = 15 * time.Second
	readTimeout  = 30 * time.Second
	writeTimeout = 60 * time.Second
	idleTimeout  = 3 * time.Minute
)

var (
	//go:embed static/*
	staticFiles embed.FS
)

func initServer() (*fiber.App, func()) {
	cacheMgr := cache.New()

	repos, settingsSvc := initDatabase(cacheMgr)

	svc := initServices(repos, settingsSvc, cacheMgr)
	app := initApp(svc, settingsSvc)
	stopJobs := registerListeners(settingsSvc, app, svc)

	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), drainTimeout)
		defer cancel()

		stopJobs(ctx)

		if err := cacheMgr.Close(); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Msg("valkey cache close error")
		}
	}

	return app, cleanup
}

func initApp(svc *services, settingsSvc settings.Service) *fiber.App {
	siteName := settingsSvc.Get(context.Background(), config.SettingSiteName)

	app := fiber.New(fiber.Config{
		ProxyHeader: "CF-Connecting-IP",
		TrustProxy:  true,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Loopback: true,
			Private:  true,
		},
		EnableIPValidation:   true,
		CaseSensitive:        true,
		DisableFlashMessages: true,
		AppName:              siteName,
		ErrorHandler:         middleware.ErrorHandler,
		ReadTimeout:          readTimeout,
		WriteTimeout:         writeTimeout,
		IdleTimeout:          idleTimeout,
	})

	middleware.Setup(app, settingsSvc)
	app.Use(middleware.Metrics())

	ctrlService := controllers.Service{
		SettingsService: settingsSvc,
		HealthService:   svc.health,
		SiteInfoService: svc.siteInfo,
		StaticFS:        svc.staticFS,
		HTMLContent:     svc.htmlContent,
	}
	routes.PublicRoutes(ctrlService, app)

	logRoutes(app)

	return app
}

func logRoutes(app *fiber.App) {
	rs := app.GetRoutes(true)

	if logger.Log.Debug().Enabled() {
		slices.SortFunc(rs, func(a, b fiber.Route) int {
			if pathCmp := cmp.Compare(a.Path, b.Path); pathCmp != 0 {
				return pathCmp
			}
			return cmp.Compare(a.Method, b.Method)
		})

		methodWidth := len("METHOD")
		pathWidth := len("PATH")
		for _, r := range rs {
			if len(r.Method) > methodWidth {
				methodWidth = len(r.Method)
			}
			if len(r.Path) > pathWidth {
				pathWidth = len(r.Path)
			}
		}

		border := "+" + strings.Repeat("-", methodWidth+2) + "+" + strings.Repeat("-", pathWidth+2) + "+"
		var b strings.Builder
		b.WriteString("\n")
		b.WriteString(border + "\n")
		b.WriteString(fmt.Sprintf("| %-*s | %-*s |\n", methodWidth, "METHOD", pathWidth, "PATH"))
		b.WriteString(border + "\n")
		for _, r := range rs {
			b.WriteString(fmt.Sprintf("| %-*s | %-*s |\n", methodWidth, r.Method, pathWidth, r.Path))
		}
		b.WriteString(border)

		logger.Log.Debug().Msgf("registered routes:%s", b.String())
	}

	logger.Log.Info().Msgf("%d routes mounted", len(rs))
}
