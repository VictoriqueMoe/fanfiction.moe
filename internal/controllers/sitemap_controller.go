package controllers

import (
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/sitemap"

	"github.com/gofiber/fiber/v3"
)

const (
	robotsContentType  = "text/plain; charset=utf-8"
	sitemapContentType = "application/xml; charset=utf-8"
	tdmRepContentType  = "application/json"
)

func (s *Service) getAllSitemapRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupRobots,
		s.setupSitemap,
		s.setupTDMRep,
	}
}

func (s *Service) setupRobots(r fiber.Router) {
	r.Get(sitemap.RobotsPath, func(ctx fiber.Ctx) error {
		ctx.Set(fiber.HeaderContentType, robotsContentType)

		return ctx.Send(s.SitemapService.Robots(ctx.Context()))
	})
}

func (s *Service) setupSitemap(r fiber.Router) {
	r.Get(sitemap.SitemapPath, middleware.OnlyVerifiedCrawlers(s.CrawlerChecker), func(ctx fiber.Ctx) error {
		body, err := s.SitemapService.Sitemap(ctx.Context())
		if err != nil {
			return utils.InternalError(ctx, "failed to build the sitemap", err)
		}

		ctx.Set(fiber.HeaderContentType, sitemapContentType)

		return ctx.Send(body)
	})
}

func (s *Service) setupTDMRep(r fiber.Router) {
	r.Get(sitemap.TDMRepPath, func(ctx fiber.Ctx) error {
		body, err := s.SitemapService.TDMRep(ctx.Context())
		if err != nil {
			return utils.InternalError(ctx, "failed to build tdmrep.json", err)
		}

		ctx.Set(fiber.HeaderContentType, tdmRepContentType)

		return ctx.Send(body)
	})
}
