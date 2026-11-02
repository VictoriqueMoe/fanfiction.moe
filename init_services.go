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
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/siteinfo"
	"fanfiction.moe/internal/storage"
	"fanfiction.moe/internal/storage/engines"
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
	storageSvc := storage.NewService(engines.NewLocal(settingsSvc), repos.StoredFile)
	uploadSvc := upload.NewService(settingsSvc, storageSvc, repos.StoredFile, mediaProc)
	uploader := media.NewUploader(uploadSvc, settingsSvc, mediaProc)
	blockSvc := block.NewService(repos.Block, repos.Role)
	notificationSvc := notification.NewService(repos.Notification, repos.User, repos.Block, hub, emailSvc, settingsSvc)
	mentionSvc := mention.NewService(repos.User, blockSvc, notificationSvc)
	commentSvc := comment.NewService(repos.Comment, repos.User, authzSvc, blockSvc, notificationSvc, mentionSvc, uploadSvc, uploader, settingsSvc, textFilter)
	categorySvc := category.NewService(repos.Category, repos.AuditLog, authzSvc, textFilter)
	fanficSvc := fanfic.NewService(
		repos.Fanfic,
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
		upload:           uploadSvc,
		block:            blockSvc,
		notification:     notificationSvc,
		comment:          commentSvc,
		category:         categorySvc,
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
