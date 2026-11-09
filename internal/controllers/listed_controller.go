package controllers

import (
	"errors"

	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/model"

	"github.com/gofiber/fiber/v3"
)

func (s *Service) getAllListedRoutes() []FSetupRoute {
	return []FSetupRoute{s.setupFandomForTitle, s.setupLinkFandom}
}

func (s *Service) setupFandomForTitle(r fiber.Router) {
	r.Post("/titles/:kind/:externalId/fandom", s.requireAuth(), s.fandomForTitle)
}

func (s *Service) setupLinkFandom(r fiber.Router) {
	r.Post("/categories/:id/listed-title", s.requireAuth(), s.linkFandom)
}

func (s *Service) linkFandom(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	fandom, err := s.ListedService.LinkFandom(ctx.Context(), utils.UserID(ctx), id)
	if errors.Is(err, category.ErrNotFound) {
		return utils.NotFound(ctx, err.Error())
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to link the fandom to its listed title", err)
	}

	return ctx.JSON(fandom)
}

func (s *Service) fandomForTitle(ctx fiber.Ctx) error {
	kind, ok := model.ParseExternalKind(ctx.Params("kind"))
	if !ok {
		return utils.NotFound(ctx, listed.ErrUnknownTitle.Error())
	}

	ref := model.ExternalRef{Kind: kind, ExternalID: ctx.Params("externalId")}
	fandom, err := s.ListedService.FandomForTitle(ctx.Context(), utils.UserID(ctx), ref)
	if errors.Is(err, listed.ErrUnknownTitle) {
		return utils.NotFound(ctx, err.Error())
	}
	if err != nil {
		return utils.InternalError(ctx, "failed to make the fandom for that title", err)
	}

	return ctx.JSON(fandom)
}
