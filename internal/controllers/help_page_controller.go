package controllers

import (
	"errors"

	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/helppage"

	"github.com/gofiber/fiber/v3"
)

const (
	helpPageParam       = "slug"
	helpPageContentType = "text/markdown; charset=utf-8"
)

func (s *Service) getAllHelpPageRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupHelpPage,
	}
}

func (s *Service) setupHelpPage(r fiber.Router) {
	r.Get("/help-pages/:"+helpPageParam, s.helpPage)
}

func (s *Service) helpPage(ctx fiber.Ctx) error {
	text, err := s.HelpPageService.Page(ctx.Params(helpPageParam))
	switch {
	case errors.Is(err, helppage.ErrNotFound):
		return utils.NotFound(ctx, "page not found")
	case err != nil:
		return utils.InternalError(ctx, "failed to load the page", err)
	}

	ctx.Set(fiber.HeaderContentType, helpPageContentType)

	return ctx.Send(text)
}
