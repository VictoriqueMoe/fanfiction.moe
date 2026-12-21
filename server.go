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

	"fanfiction.moe/internal/admin"
	"fanfiction.moe/internal/announcement"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bookmark"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/category/listed/backfill"
	"fanfiction.moe/internal/category/wrangling"
	"fanfiction.moe/internal/character"
	"fanfiction.moe/internal/chat"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/export"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/giphy"
	giphyfavourite "fanfiction.moe/internal/giphy/favourite"
	"fanfiction.moe/internal/health"
	"fanfiction.moe/internal/helppage"
	"fanfiction.moe/internal/importer"
	"fanfiction.moe/internal/linkpreview"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/media"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/notification/push"
	"fanfiction.moe/internal/og"
	"fanfiction.moe/internal/profile"
	"fanfiction.moe/internal/report"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/routes"
	"fanfiction.moe/internal/search"
	"fanfiction.moe/internal/series"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/siteinfo"
	"fanfiction.moe/internal/sitemap"
	"fanfiction.moe/internal/storage"
	"fanfiction.moe/internal/storage/engine"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/suggestion"
	"fanfiction.moe/internal/twofactor"
	"fanfiction.moe/internal/universe"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/user"
	"fanfiction.moe/internal/ws"

	"github.com/gofiber/fiber/v3"
)

type (
	services struct {
		hub              *ws.Hub
		mediaProc        *media.Processor
		storage          storage.Service
		storageEngines   []engine.Engine
		upload           upload.Service
		block            block.Service
		notification     notification.Service
		push             push.Service
		comment          comment.Service
		category         category.Service
		character        character.Service
		wrangling        wrangling.Service
		search           search.Service
		fanfic           fanfic.Service
		giphy            giphy.Service
		giphyFavourite   giphyfavourite.Service
		linkPreview      linkpreview.Service
		subscription     subscription.Service
		bookmark         bookmark.Service
		series           series.Service
		universe         universe.Service
		announcement     announcement.Service
		suggestion       suggestion.Service
		chat             chat.Service
		importer         importer.Service
		listed           listed.Service
		backfill         backfill.Service
		export           export.Service
		profile          profile.Service
		report           report.Service
		sitemap          sitemap.Service
		og               og.Resolver
		ogImages         *og.ImageService
		admin            admin.Service
		settings         settings.Service
		cache            *cache.Manager
		health           health.Service
		siteInfo         siteinfo.Service
		authz            authz.Service
		user             user.Service
		email            email.Service
		twoFactor        twofactor.Service
		twoFactorCookies *cookie.Builder
		trustedDevices   *cookie.Builder
		auth             auth.Service
		rateLimiter      *middleware.RateLimiter
		crawlerFeeds     *feed.Service
		dronebl          *dronebl.Checker
		repos            *repository.Repositories
		helpPages        *helppage.Service
		staticFS         fs.FS
		htmlContent      string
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

	//go:embed frontend/src/content/legal/*.md
	helpPageFiles embed.FS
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

		if err := svc.mediaProc.Shutdown(ctx); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Msg("media processor did not drain in time")
		}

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
		StreamRequestBody:    true,

		DisablePreParseMultipartForm: true,
	})

	middleware.Setup(app, settingsSvc, svc.auth, svc.authz, svc.dronebl)
	app.Use(middleware.Metrics())

	ctrlService := controllers.Service{
		AdminService:     svc.admin,
		AuthService:      svc.auth,
		AuthzService:     svc.authz,
		UserService:      svc.user,
		TwoFactorService: svc.twoFactor,
		TwoFactorCookies: svc.twoFactorCookies,
		TrustedDevices:   svc.trustedDevices,
		SettingsService:  settingsSvc,
		HealthService:    svc.health,
		SiteInfoService:  svc.siteInfo,
		RateLimiter:      svc.rateLimiter,
		Hub:              svc.hub,

		BlockService:        svc.block,
		NotificationService: svc.notification,
		PushService:         svc.push,
		CommentService:      svc.comment,
		CategoryService:     svc.category,
		CharacterService:    svc.character,
		WranglingService:    svc.wrangling,
		SearchService:       svc.search,
		FanficService:       svc.fanfic,
		StorageService:      svc.storage,
		UploadService:       svc.upload,

		GiphyService:          svc.giphy,
		GiphyFavouriteService: svc.giphyFavourite,
		LinkPreviewService:    svc.linkPreview,
		SubscriptionService:   svc.subscription,
		BookmarkService:       svc.bookmark,
		SeriesService:         svc.series,
		UniverseService:       svc.universe,
		AnnouncementService:   svc.announcement,
		SuggestionService:     svc.suggestion,
		ChatService:           svc.chat,
		ImportService:         svc.importer,
		ListedService:         svc.listed,
		ExportService:         svc.export,
		ProfileService:        svc.profile,
		ReportService:         svc.report,
		SitemapService:        svc.sitemap,
		OGResolver:            svc.og,
		OGImageService:        svc.ogImages,
		CrawlerChecker:        svc.dronebl,
		HelpPageService:       svc.helpPages,

		StaticFS:    svc.staticFS,
		HTMLContent: svc.htmlContent,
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
