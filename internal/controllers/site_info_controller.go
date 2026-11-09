package controllers

import (
	"fanfiction.moe/internal/controllers/utils"

	"github.com/gofiber/fiber/v3"
)

func (s *Service) getAllSiteInfoRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupSiteInfoRoute,
	}
}

func (s *Service) setupSiteInfoRoute(r fiber.Router) {
	r.Get("/site-info", s.siteInfo)
}

func (s *Service) siteInfo(ctx fiber.Ctx) error {
	info, err := s.SiteInfoService.Get(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to load site info", err)
	}

	return ctx.JSON(info)
}
