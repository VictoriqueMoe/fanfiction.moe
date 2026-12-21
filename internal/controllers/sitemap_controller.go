package controllers

import (
	"errors"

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
		s.setupTDMRep,
		s.setupAppLinks,
		s.setupSitemapIndex,
		s.setupSitemapPages,
		s.setupSitemapCategories,
		s.setupSitemapStories,
	}
}

func (s *Service) setupRobots(r fiber.Router) {
	r.Get(sitemap.RobotsPath, s.robots)
}

func (s *Service) setupTDMRep(r fiber.Router) {
	r.Get(sitemap.TDMRepPath, s.tdmRep)
}

func (s *Service) setupAppLinks(r fiber.Router) {
	r.Get(sitemap.AppLinksPath, s.appLinks)
}

func (s *Service) setupSitemapIndex(r fiber.Router) {
	r.Get(sitemap.SitemapPath, s.optionalAuth(), middleware.OnlyVerifiedCrawlers(s.CrawlerChecker), s.sitemapIndex)
}

func (s *Service) setupSitemapPages(r fiber.Router) {
	r.Get(sitemap.PagesPath, s.optionalAuth(), middleware.OnlyVerifiedCrawlers(s.CrawlerChecker), s.sitemapPages)
}

func (s *Service) setupSitemapCategories(r fiber.Router) {
	r.Get(sitemap.CategoriesPath, s.optionalAuth(), middleware.OnlyVerifiedCrawlers(s.CrawlerChecker), s.sitemapCategories)
}

func (s *Service) setupSitemapStories(r fiber.Router) {
	r.Get(sitemap.StoriesPath, s.optionalAuth(), middleware.OnlyVerifiedCrawlers(s.CrawlerChecker), s.sitemapStories)
}

func (s *Service) robots(ctx fiber.Ctx) error {
	ctx.Set(fiber.HeaderContentType, robotsContentType)

	return ctx.Send(s.SitemapService.Robots(ctx.Context()))
}

func (s *Service) tdmRep(ctx fiber.Ctx) error {
	body, err := s.SitemapService.TDMRep(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to build tdmrep.json", err)
	}

	ctx.Set(fiber.HeaderContentType, tdmRepContentType)

	return ctx.Send(body)
}

func (s *Service) appLinks(ctx fiber.Ctx) error {
	body, err := s.SitemapService.AppLinks(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to build assetlinks.json", err)
	}

	ctx.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)

	return ctx.Send(body)
}

func (s *Service) sitemapIndex(ctx fiber.Ctx) error {
	body, err := s.SitemapService.Index(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to build the sitemap index", err)
	}

	return sendSitemap(ctx, body)
}

func (s *Service) sitemapPages(ctx fiber.Ctx) error {
	body, err := s.SitemapService.Pages(ctx.Context())
	if err != nil {
		return utils.InternalError(ctx, "failed to build the pages sitemap", err)
	}

	return sendSitemap(ctx, body)
}

func (s *Service) sitemapCategories(ctx fiber.Ctx) error {
	body, err := s.SitemapService.Categories(ctx.Context(), fiber.Params[int](ctx, sitemap.FileParam, -1))
	switch {
	case errors.Is(err, sitemap.ErrNoSuchFile):
		return utils.NotFound(ctx, "sitemap file not found")
	case err != nil:
		return utils.InternalError(ctx, "failed to build the categories sitemap", err)
	}

	return sendSitemap(ctx, body)
}

func (s *Service) sitemapStories(ctx fiber.Ctx) error {
	body, err := s.SitemapService.Stories(ctx.Context(), fiber.Params[int](ctx, sitemap.FileParam, -1))
	switch {
	case errors.Is(err, sitemap.ErrNoSuchFile):
		return utils.NotFound(ctx, "sitemap file not found")
	case err != nil:
		return utils.InternalError(ctx, "failed to build the stories sitemap", err)
	}

	return sendSitemap(ctx, body)
}

func sendSitemap(ctx fiber.Ctx, body []byte) error {
	ctx.Set(fiber.HeaderContentType, sitemapContentType)

	return ctx.Send(body)
}
