package controllers

import (
	"io/fs"

	"fanfiction.moe/internal/admin"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/health"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/search"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/siteinfo"
	"fanfiction.moe/internal/storage"
	"fanfiction.moe/internal/twofactor"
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
		SessionManager   *session.Manager
		TwoFactorCookies *cookie.Builder
		TrustedDevices   *cookie.Builder
		SettingsService  settings.Service
		HealthService    health.Service
		SiteInfoService  siteinfo.Service
		RateLimiter      *middleware.RateLimiter
		ReadBudget       *middleware.ReadBudget
		Hub              *ws.Hub

		BlockService        block.Service
		NotificationService notification.Service
		CommentService      comment.Service
		CategoryService     category.Service
		SearchService       search.Service
		FanficService       fanfic.Service
		StorageService      storage.Service

		StaticFS    fs.FS
		HTMLContent string
	}
)

func (s *Service) GetAPIRoutes() []FSetupRoute {
	var all []FSetupRoute
	all = append(all, s.getAllAuthRoutes()...)
	all = append(all, s.getAllTwoFactorRoutes()...)
	all = append(all, s.getAllAdminRoutes()...)
	all = append(all, s.getAllWebSocketRoutes()...)
	all = append(all, s.getAllBlockRoutes()...)
	all = append(all, s.getAllNotificationRoutes()...)
	all = append(all, s.getAllCommentRoutes()...)
	all = append(all, s.getAllCategoryRoutes()...)
	all = append(all, s.getAllSearchRoutes()...)
	all = append(all, s.getAllFanficRoutes()...)
	return all
}

func (s *Service) GetPageRoutes() []FSetupRoute {
	var all []FSetupRoute
	all = append(all, s.getAllHealthRoutes()...)
	all = append(all, s.getAllUploadRoutes()...)
	all = append(all, s.getAllRobotsRoutes()...)
	all = append(all, s.getAllSPARoutes()...)
	return all
}
