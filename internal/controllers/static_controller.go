package controllers

import (
	"context"
	"mime"
	"strings"

	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/og"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/google/uuid"
)

const (
	notFoundPath    = "/not-found"
	storyPagePath   = "/stories/:id<guid>"
	chapterPagePath = "/stories/:id<guid>/chapters/:number<int>"
)

func init() {
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

func (s *Service) getAllUploadRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupUploads,
	}
}

func (s *Service) setupUploads(r fiber.Router) {
	r.Get("/uploads/*", s.optionalAuth(), s.serveUpload)
}

func (s *Service) serveUpload(ctx fiber.Ctx) error {
	key := ctx.Params("*")
	viewerID := utils.UserID(ctx)

	for _, visible := range []func(context.Context, string, uuid.UUID) (bool, error){s.FanficService.CanSeeUpload, s.ChatService.CanSeeUpload} {
		allowed, err := visible(ctx.Context(), key, viewerID)
		if err != nil {
			return utils.InternalError(ctx, "failed to check who may see the file", err)
		}
		if !allowed {
			return utils.NotFound(ctx, "file not found")
		}
	}

	info, err := s.StorageService.Stat(ctx.Context(), key)
	if err != nil {
		return utils.StoredObjectError(ctx, err)
	}

	return utils.SendStoredObject(ctx, s.StorageService, info)
}

func (s *Service) getAllSPARoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupSPA,
	}
}

func (s *Service) setupSPA(r fiber.Router) {
	embeddedStaticHandler := static.New("", static.Config{
		FS: s.StaticFS,
	})

	render := func(ctx fiber.Ctx, resolve func(context.Context, string) og.Meta) error {
		path := ctx.Path()

		status := fiber.StatusOK
		if path == notFoundPath {
			status = fiber.StatusNotFound
		}

		meta := resolve(ctx.Context(), path)
		if meta.Robots == og.HiddenRobots {
			ctx.Set(middleware.RobotsHeader, meta.Robots)
		}

		return ctx.Status(status).Type("html").Send(og.Render([]byte(s.HTMLContent), meta))
	}

	storyPage := func(ctx fiber.Ctx) error {
		if middleware.StoryMetaWithheld(ctx) {
			return render(ctx, s.OGResolver.Withheld)
		}

		return render(ctx, s.OGResolver.Resolve)
	}

	meterStoryPage := s.RateLimiter.MeterStoryPages(s.CrawlerChecker)
	r.Get(storyPagePath, s.optionalAuth(), meterStoryPage, storyPage)
	r.Get(chapterPagePath, s.optionalAuth(), meterStoryPage, storyPage)

	r.Get("/*", func(ctx fiber.Ctx) error {
		if strings.Contains(ctx.Path(), ".") {
			return embeddedStaticHandler(ctx)
		}

		if og.StoryPath(ctx.Path()) {
			return render(ctx, s.OGResolver.Withheld)
		}

		return render(ctx, s.OGResolver.Resolve)
	})
}
