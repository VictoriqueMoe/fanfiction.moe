package controllers

import (
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

func (s *Service) limitUploads() fiber.Handler {
	return s.RateLimiter.Limit(cache.RateLimitUploads, config.SettingRateLimitUploads, middleware.ByUploader)
}

func (s *Service) requireAuth() fiber.Handler {
	return middleware.RequireAuth(s.SessionManager, s.AuthService)
}

func (s *Service) optionalAuth() fiber.Handler {
	return middleware.OptionalAuth(s.SessionManager, s.AuthService)
}

func (s *Service) requirePerm(perm authz.Permission) fiber.Handler {
	return middleware.RequirePermission(s.SessionManager, s.AuthService, s.AuthzService, perm)
}
