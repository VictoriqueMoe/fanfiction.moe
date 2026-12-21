package controllers

import (
	"io/fs"

	"fanfiction.moe/internal/admin"
	"fanfiction.moe/internal/announcement"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bookmark"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/category/wrangling"
	"fanfiction.moe/internal/character"
	"fanfiction.moe/internal/chat"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/dronebl"
	"fanfiction.moe/internal/export"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/giphy"
	giphyfavourite "fanfiction.moe/internal/giphy/favourite"
	"fanfiction.moe/internal/health"
	"fanfiction.moe/internal/helppage"
	"fanfiction.moe/internal/importer"
	"fanfiction.moe/internal/linkpreview"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/notification/push"
	"fanfiction.moe/internal/og"
	"fanfiction.moe/internal/profile"
	"fanfiction.moe/internal/report"
	"fanfiction.moe/internal/search"
	"fanfiction.moe/internal/series"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/siteinfo"
	"fanfiction.moe/internal/sitemap"
	"fanfiction.moe/internal/storage"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/suggestion"
	"fanfiction.moe/internal/twofactor"
	"fanfiction.moe/internal/universe"
	"fanfiction.moe/internal/upload"
	usersvc "fanfiction.moe/internal/user"
	"fanfiction.moe/internal/ws"
)

type (
	Service struct {
		AdminService     admin.Service
		AuthService      auth.Service
		AuthzService     authz.Service
		UserService      usersvc.Service
		TwoFactorService twofactor.Service
		TwoFactorCookies *cookie.Builder
		TrustedDevices   *cookie.Builder
		SettingsService  settings.Service
		HealthService    health.Service
		SiteInfoService  siteinfo.Service
		RateLimiter      *middleware.RateLimiter
		Hub              *ws.Hub

		BlockService        block.Service
		NotificationService notification.Service
		PushService         push.Service
		CommentService      comment.Service
		CategoryService     category.Service
		CharacterService    character.Service
		WranglingService    wrangling.Service
		SearchService       search.Service
		FanficService       fanfic.Service
		StorageService      storage.Service
		UploadService       upload.Service

		GiphyService          giphy.Service
		GiphyFavouriteService giphyfavourite.Service
		LinkPreviewService    linkpreview.Service
		SubscriptionService   subscription.Service
		BookmarkService       bookmark.Service
		SeriesService         series.Service
		UniverseService       universe.Service
		AnnouncementService   announcement.Service
		SuggestionService     suggestion.Service
		ChatService           chat.Service
		ImportService         importer.Service
		ListedService         listed.Service
		ExportService         export.Service
		ProfileService        profile.Service
		ReportService         report.Service
		SitemapService        sitemap.Service
		OGResolver            og.Resolver
		OGImageService        *og.ImageService
		CrawlerChecker        *dronebl.Checker
		HelpPageService       *helppage.Service

		StaticFS    fs.FS
		HTMLContent string
	}
)

func (s *Service) GetAPIRoutes() []FSetupRoute {
	var all []FSetupRoute
	all = append(all, s.getAllAuthRoutes()...)
	all = append(all, s.getAllSiteInfoRoutes()...)
	all = append(all, s.getAllTwoFactorRoutes()...)
	all = append(all, s.getAllAdminRoutes()...)
	all = append(all, s.getAllWebSocketRoutes()...)
	all = append(all, s.getAllBlockRoutes()...)
	all = append(all, s.getAllNotificationRoutes()...)
	all = append(all, s.getAllPushRoutes()...)
	all = append(all, s.getAllCommentRoutes()...)
	all = append(all, s.getAllCategoryRoutes()...)
	all = append(all, s.getAllSearchRoutes()...)
	all = append(all, s.getAllFanficRoutes()...)
	all = append(all, s.getAllGiphyRoutes()...)
	all = append(all, s.getAllLinkPreviewRoutes()...)
	all = append(all, s.getAllBookmarkRoutes()...)
	all = append(all, s.getAllSubscriptionRoutes()...)
	all = append(all, s.getAllSeriesRoutes()...)
	all = append(all, s.getAllUniverseRoutes()...)
	all = append(all, s.getAllAnnouncementRoutes()...)
	all = append(all, s.getAllSuggestionRoutes()...)
	all = append(all, s.getAllChatRoutes()...)
	all = append(all, s.getAllCharacterRoutes()...)
	all = append(all, s.getAllWranglingRoutes()...)
	all = append(all, s.getAllImportRoutes()...)
	all = append(all, s.getAllListedRoutes()...)
	all = append(all, s.getAllExportRoutes()...)
	all = append(all, s.getAllProfileRoutes()...)
	all = append(all, s.getAllReportRoutes()...)
	all = append(all, s.getAllHelpPageRoutes()...)
	return all
}

func (s *Service) GetPageRoutes() []FSetupRoute {
	var all []FSetupRoute
	all = append(all, s.getAllHealthRoutes()...)
	all = append(all, s.getAllUploadRoutes()...)
	all = append(all, s.getAllSitemapRoutes()...)
	all = append(all, s.getAllOGImageRoutes()...)
	all = append(all, s.getAllSPARoutes()...)
	return all
}
