package controllers

import (
	"mime"
	"strings"

	"fanfiction.moe/internal/config"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

const (
	notFoundPath = "/not-found"
)

func init() {
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

func (s *Service) getAllRobotsRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupRobots,
	}
}

func (s *Service) setupRobots(r fiber.Router) {
	r.Get("/robots.txt", func(ctx fiber.Ctx) error {
		ctx.Type("txt")

		if s.SettingsService.GetBool(ctx.Context(), config.SettingPrivateMode) {
			return ctx.SendString("User-agent: *\nDisallow: /\n")
		}

		return ctx.SendString("User-agent: *\nAllow: /\n")
	})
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

	r.Get("/*", func(ctx fiber.Ctx) error {
		path := ctx.Path()
		if strings.Contains(path, ".") {
			return embeddedStaticHandler(ctx)
		}

		status := fiber.StatusOK
		if path == notFoundPath {
			status = fiber.StatusNotFound
		}

		return ctx.Status(status).Type("html").SendString(s.HTMLContent)
	})
}
