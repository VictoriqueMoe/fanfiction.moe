package controllers

import (
	"errors"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/linkpreview"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

const (
	linkPreviewLimit = 120
)

func (s *Service) getAllLinkPreviewRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupLinkPreviewRoute,
	}
}

func (s *Service) setupLinkPreviewRoute(r fiber.Router) {
	r.Get("/link-preview", s.optionalAuth(), s.RateLimiter.Limit(cache.RateLimitLinkPreview, linkPreviewLimit, middleware.ByClientIP), s.linkPreview)
}

func (s *Service) linkPreview(ctx fiber.Ctx) error {
	rawURL := ctx.Query("url")

	preview, err := s.LinkPreviewService.Resolve(ctx.Context(), rawURL)
	if err != nil {
		if errors.Is(err, linkpreview.ErrInvalidURL) {
			return utils.BadRequest(ctx, "url must be an absolute http or https url")
		}

		return utils.InternalError(ctx, "failed to resolve link preview", err)
	}

	return ctx.JSON(preview)
}
