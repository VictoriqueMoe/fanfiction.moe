package main

import (
	"context"
	"io/fs"
	"net"
	"strings"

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
	"fanfiction.moe/internal/contentfilter"
	bannedgiphyrule "fanfiction.moe/internal/contentfilter/rules/bannedgiphy"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/export"
	"fanfiction.moe/internal/external"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/giphy"
	"fanfiction.moe/internal/giphy/banlist"
	giphyfavourite "fanfiction.moe/internal/giphy/favourite"
	"fanfiction.moe/internal/health"
	"fanfiction.moe/internal/helppage"
	"fanfiction.moe/internal/importer"
	"fanfiction.moe/internal/linkpreview"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/media"
	"fanfiction.moe/internal/mention"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/notification/push"
	"fanfiction.moe/internal/og"
	"fanfiction.moe/internal/profile"
	"fanfiction.moe/internal/report"
	"fanfiction.moe/internal/repository"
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
	"fanfiction.moe/internal/viewhash"
	"fanfiction.moe/internal/ws"
)

const (
	baseURLPlaceholder = "__BASE_URL__"
	helpPagesDir       = "frontend/src/content/legal"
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

	helpPagesFS, err := fs.Sub(helpPageFiles, helpPagesDir)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to create help pages sub-filesystem")
	}

	hub := ws.NewHub()
	authzSvc := authz.NewService(repos.Role, repos.Permission)
	authManager := auth.New(repos.Session, settingsSvc, hub)
	identityFilter := contentfilter.New(slursrule.NewStrict())
	userSvc := user.NewService(repos.User, repos.Role, settingsSvc)
	emailSvc := email.NewService(settingsSvc)
	siteInfoSvc := siteinfo.NewService(settingsSvc, emailSvc, cacheManager)

	giphyBanlist, err := banlist.NewService(context.Background(), repos.BannedGiphy)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to load the banned gif list")
	}

	twoFactorSvc, err := twofactor.NewService(repos.TwoFactor, userSvc, settingsSvc, repos.AuditLog, config.Cfg.TOTPEncryptionKey)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to init two-factor authentication")
	}

	authSvc := auth.NewService(
		userSvc,
		authManager,
		settingsSvc,
		repos.Invite,
		repos.User,
		repos.PasswordReset,
		repos.EmailVerification,
		repos.AuditLog,
		emailSvc,
		identityFilter,
		twoFactorSvc,
	)

	adminSvc := admin.NewService(
		repos.User,
		repos.Search,
		repos.Role,
		repos.AuditLog,
		repos.Invite,
		repos.Permission,
		settingsSvc,
		emailSvc,
		authSvc,
		giphyBanlist,
	)

	crawlerFeeds := feed.New(settingsSvc, cacheManager)
	droneblChecker := dronebl.New(settingsSvc, cacheManager, net.DefaultResolver, crawlerFeeds, authzSvc)

	giphySvc := giphy.NewService(giphyBanlist, cacheManager)
	textFilter := contentfilter.New(slursrule.New(), bannedgiphyrule.New(giphyBanlist, giphySvc))
	mediaProc := media.NewProcessor(0)
	storageMgr, storageEngines := initStorage(settingsSvc)
	storageSvc := storage.NewService(storageMgr, repos.StoredFile, settingsSvc)

	ogImages, err := og.NewImageService(repos.Fanfic, repos.Character, repos.Series, repos.Category, storageSvc, settingsSvc, cacheManager)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to load the story card fonts")
	}

	backfilled, err := storageSvc.BackfillLocal(context.Background())
	if err != nil {
		logger.Log.Error().Err(err).Int("registered", backfilled).Msg("some local uploads could not be read and are unregistered, they will 404 until the listed paths are readable by the app")
	} else if backfilled > 0 {
		logger.Log.Info().Int("registered", backfilled).Msg("registered existing local uploads in stored_files")
	}

	uploadSvc := upload.NewService(settingsSvc, storageSvc, repos.StoredFile, mediaProc)
	blockSvc := block.NewService(repos.Block, repos.Role)
	pushSvc := push.NewService(repos.PushInstallation, settingsSvc, config.Cfg.FCMCredentialsFile)
	notificationSvc := notification.NewService(repos.Notification, repos.User, repos.Block, hub, emailSvc, pushSvc, settingsSvc)
	mentionSvc := mention.NewService(repos.User, blockSvc, notificationSvc)
	commentSvc := comment.NewService(repos.Comment, repos.User, authzSvc, blockSvc, notificationSvc, mentionSvc, uploadSvc, settingsSvc, textFilter)
	categorySvc := category.NewService(repos.Category, textFilter, blockSvc)
	subscriptionSvc := subscription.NewService(repos.Subscription, repos.Fanfic, repos.Series, repos.User, repos.Category, repos.Character, blockSvc, notificationSvc)
	characterSvc := character.NewService(repos.Character, repos.Category, repos.Subscription, repos.Wrangling, repos.AuditLog, categorySvc, subscriptionSvc, commentSvc, uploadSvc, settingsSvc, authzSvc, blockSvc)
	searchSvc := search.NewService(repos.Search, repos.Category, blockSvc)
	fanficSvc := fanfic.NewService(
		repos.Fanfic,
		repos.Search,
		repos.Category,
		repos.Character,
		categorySvc,
		characterSvc,
		repos.User,
		repos.AuditLog,
		authzSvc,
		blockSvc,
		mentionSvc,
		commentSvc,
		uploadSvc,
		settingsSvc,
		textFilter,
		viewhash.New(cacheManager),
		repos.Kudos,
		repos.Bookmark,
		repos.Series,
		subscriptionSvc,
		repos.Inspiration,
		notificationSvc,
		cacheManager,
	)
	go fanficSvc.CountViews(context.Background())
	externalSources := external.New(settingsSvc)
	listedSvc := listed.NewService(repos.Listed, repos.Category, repos.Wrangling, externalSources, categorySvc, notificationSvc, hub)
	bookmarkSvc := bookmark.NewService(repos.Bookmark, repos.Fanfic, blockSvc, fanficSvc, textFilter)
	seriesSvc := series.NewService(repos.Series, repos.Fanfic, fanficSvc, subscriptionSvc, blockSvc, uploadSvc, settingsSvc)
	universeSvc := universe.NewService(repos.LorePage, repos.Category, repos.Universe, repos.AuditLog, categorySvc, commentSvc, subscriptionSvc, uploadSvc, blockSvc, settingsSvc)

	return &services{
		hub:            hub,
		mediaProc:      mediaProc,
		storage:        storageSvc,
		storageEngines: storageEngines,
		upload:         uploadSvc,
		block:          blockSvc,
		notification:   notificationSvc,
		push:           pushSvc,
		comment:        commentSvc,
		category:       categorySvc,
		character:      characterSvc,
		wrangling:      wrangling.NewService(repos.Wrangling, repos.Category, repos.Character, repos.Fanfic, categorySvc, repos.AuditLog, authzSvc, notificationSvc),
		search:         searchSvc,
		fanfic:         fanficSvc,
		giphy:          giphySvc,
		giphyFavourite: giphyfavourite.NewService(repos.GiphyFavourite),
		linkPreview:    linkpreview.NewService(cacheManager, settingsSvc),
		subscription:   subscriptionSvc,
		bookmark:       bookmarkSvc,
		series:         seriesSvc,
		universe:       universeSvc,
		announcement:   announcement.NewService(repos.Announcement, repos.AuditLog, commentSvc, mentionSvc, hub),
		suggestion:     suggestion.NewService(repos.Suggestion, repos.AuditLog, authzSvc, notificationSvc, commentSvc, textFilter),
		importer:       importer.NewService(importer.New(), repos.Category, repos.Character, repos.PendingCharacter, repos.User, universeSvc, characterSvc, fanficSvc, listedSvc),
		listed:         listedSvc,
		backfill:       backfill.NewService(repos.Listed, listedSvc),
		export:         export.NewService(export.NewEngineManager(), fanficSvc, repos.Fanfic, storageSvc, settingsSvc),
		profile:        profile.NewService(repos.User, repos.Fanfic, repos.AuditLog, userSvc, uploadSvc, settingsSvc, textFilter, identityFilter, blockSvc),
		report: report.NewService(
			repos.Report,
			repos.User,
			repos.AuditLog,
			repos.Fanfic,
			repos.Comment,
			repos.Bookmark,
			repos.Category,
			repos.Character,
			repos.LorePage,
			repos.Chat,
			notificationSvc,
			authzSvc,
		),
		sitemap:          sitemap.NewService(repos.Fanfic, repos.Category, settingsSvc, cacheManager),
		og:               og.NewResolver(repos.Fanfic, repos.User, repos.Category, repos.Character, repos.Announcement, seriesSvc, settingsSvc),
		ogImages:         ogImages,
		chat:             chat.NewService(repos.Chat, repos.User, repos.Role, repos.Subscription, notificationSvc, blockSvc, uploadSvc, settingsSvc, hub, textFilter),
		admin:            adminSvc,
		settings:         settingsSvc,
		cache:            cacheManager,
		health:           healthSvc,
		siteInfo:         siteInfoSvc,
		authz:            authzSvc,
		user:             userSvc,
		email:            emailSvc,
		twoFactor:        twoFactorSvc,
		twoFactorCookies: cookie.NewBuilder(settingsSvc, twofactor.ChallengeCookieName, cookie.Fixed(twofactor.ChallengeTTL)),
		trustedDevices:   cookie.NewBuilder(settingsSvc, twofactor.TrustedDeviceCookieName, cookie.Fixed(twofactor.TrustedDeviceTTL)),
		auth:             authSvc,
		rateLimiter:      middleware.NewRateLimiter(cacheManager, settingsSvc),
		crawlerFeeds:     crawlerFeeds,
		dronebl:          droneblChecker,
		repos:            repos,
		helpPages:        helppage.NewService(helpPagesFS),
		staticFS:         staticFS,
		htmlContent:      strings.ReplaceAll(string(htmlBytes), baseURLPlaceholder, baseURL),
	}
}

func initStorage(settingsSvc settings.Service) (*storage.ProviderManager, []engine.Engine) {
	ctx := context.Background()
	factory := storage.NewFactory(storage.NewEngines(settingsSvc)...)

	for _, candidate := range factory.Engines() {
		configurable, ok := candidate.(interface{ Reconfigure(context.Context) error })
		if !ok {
			continue
		}

		if err := configurable.Reconfigure(ctx); err != nil {
			logger.Log.Warn().Err(err).Str("engine", string(candidate.ID())).Msg("storage engine reconfigure failed at startup")
		}
	}

	enabledEngines := factory.EnabledEngines()
	enabled := make([]string, 0, len(enabledEngines))
	for _, candidate := range enabledEngines {
		enabled = append(enabled, string(candidate.ID()))
	}

	logger.Log.Info().Strs("engines", enabled).Msg("storage engines enabled")

	manager := storage.NewProviderManager(factory, settingsSvc)

	active, err := manager.Active(ctx)
	if err != nil {
		logger.Log.Error().Err(err).Msg("active storage engine is unavailable, new uploads will fail until it is configured")

		return manager, factory.Engines()
	}

	logger.Log.Info().Str("engine", string(active.ID())).Msg("new uploads are stored with this storage engine")

	return manager, factory.Engines()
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
