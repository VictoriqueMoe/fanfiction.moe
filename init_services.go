package main

import (
	"context"
	"io/fs"
	"net"
	"strings"

	"fanfiction.moe/internal/admin"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/dronebl/feed"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/health"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/media"
	"fanfiction.moe/internal/mention"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/search"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/siteinfo"
	"fanfiction.moe/internal/storage"
	"fanfiction.moe/internal/storage/engine"
	"fanfiction.moe/internal/twofactor"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/user"
	"fanfiction.moe/internal/viewhash"
	"fanfiction.moe/internal/ws"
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

	hub := ws.NewHub()
	sessionMgr := session.NewManager(repos.Session, settingsSvc)
	sessionMgr.SetDisconnector(hub)
	authzSvc := authz.NewService(repos.Role, repos.User, repos.Permission)
	identityFilter := contentfilter.New(slursrule.NewStrict())
	userSvc := user.NewService(repos.User, repos.Role, settingsSvc)
	emailSvc := email.NewService(settingsSvc)
	siteInfoSvc := siteinfo.NewService(settingsSvc, emailSvc, cacheManager)

	twoFactorSvc, err := twofactor.NewService(repos.TwoFactor, userSvc, settingsSvc, repos.AuditLog, sessionMgr, config.Cfg.TOTPEncryptionKey)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to init two-factor authentication")
	}

	authSvc := auth.NewService(
		userSvc,
		sessionMgr,
		repos.Session,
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
		sessionMgr,
		settingsSvc,
		emailSvc,
		authSvc,
	)

	crawlerFeeds := feed.New(settingsSvc, cacheManager)
	droneblChecker := dronebl.New(settingsSvc, cacheManager, net.DefaultResolver, crawlerFeeds)

	textFilter := contentfilter.New(slursrule.New())
	mediaProc := media.NewProcessor(0)
	storageMgr, storageEngines := initStorage(settingsSvc)
	storageSvc := storage.NewService(storageMgr, repos.StoredFile, settingsSvc)

	backfilled, err := storageSvc.BackfillLocal(context.Background())
	if err != nil {
		logger.Log.Error().Err(err).Int("registered", backfilled).Msg("some local uploads could not be read and are unregistered, they will 404 until the listed paths are readable by the app")
	} else if backfilled > 0 {
		logger.Log.Info().Int("registered", backfilled).Msg("registered existing local uploads in stored_files")
	}

	uploadSvc := upload.NewService(settingsSvc, storageSvc, repos.StoredFile, mediaProc)
	uploader := media.NewUploader(uploadSvc, settingsSvc, mediaProc)
	blockSvc := block.NewService(repos.Block, repos.Role)
	notificationSvc := notification.NewService(repos.Notification, repos.User, repos.Block, hub, emailSvc, settingsSvc)
	mentionSvc := mention.NewService(repos.User, blockSvc, notificationSvc)
	commentSvc := comment.NewService(repos.Comment, repos.User, authzSvc, blockSvc, notificationSvc, mentionSvc, uploadSvc, uploader, settingsSvc, textFilter)
	categorySvc := category.NewService(repos.Category, repos.AuditLog, authzSvc, textFilter)
	searchSvc := search.NewService(repos.Search)
	fanficSvc := fanfic.NewService(
		repos.Fanfic,
		repos.Search,
		repos.Category,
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
	)

	return &services{
		hub:              hub,
		mediaProc:        mediaProc,
		storage:          storageSvc,
		storageEngines:   storageEngines,
		upload:           uploadSvc,
		block:            blockSvc,
		notification:     notificationSvc,
		comment:          commentSvc,
		category:         categorySvc,
		search:           searchSvc,
		fanfic:           fanficSvc,
		readBudget:       middleware.NewReadBudget(cacheManager, settingsSvc, droneblChecker),
		admin:            adminSvc,
		settings:         settingsSvc,
		cache:            cacheManager,
		health:           healthSvc,
		siteInfo:         siteInfoSvc,
		session:          sessionMgr,
		authz:            authzSvc,
		user:             userSvc,
		email:            emailSvc,
		twoFactor:        twoFactorSvc,
		twoFactorCookies: cookie.NewBuilder(settingsSvc, twofactor.ChallengeCookieName, cookie.Fixed(twofactor.ChallengeTTL)),
		trustedDevices:   cookie.NewBuilder(settingsSvc, twofactor.TrustedDeviceCookieName, cookie.Fixed(twofactor.TrustedDeviceTTL)),
		auth:             authSvc,
		rateLimiter:      middleware.NewRateLimiter(cacheManager),
		crawlerFeeds:     crawlerFeeds,
		dronebl:          droneblChecker,
		repos:            repos,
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
