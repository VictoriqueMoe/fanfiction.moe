package controllers

import (
	"errors"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/suggestion"

	"github.com/gofiber/fiber/v3"
)

const (
	suggestionListDefaultLimit = 20
)

var (
	suggestionBadRequests = []error{
		suggestion.ErrEmptyBody,
		suggestion.ErrUnknownStatus,
	}
)

func (s *Service) getAllSuggestionRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListSuggestions,
		s.setupGetSuggestion,
		s.setupCreateSuggestion,
		s.setupSetSuggestionStatus,
	}
}

func (s *Service) setupListSuggestions(r fiber.Router) {
	r.Get("/suggestions", s.listSuggestions)
}

func (s *Service) setupGetSuggestion(r fiber.Router) {
	r.Get("/suggestions/:id", s.getSuggestion)
}

func (s *Service) setupCreateSuggestion(r fiber.Router) {
	r.Post("/suggestions", s.requireAuth(), s.createSuggestion)
}

func (s *Service) setupSetSuggestionStatus(r fiber.Router) {
	r.Put("/admin/suggestions/:id/status", s.requirePerm(authz.PermManageSettings), s.setSuggestionStatus)
}

func suggestionError(ctx fiber.Ctx, err error, failure string) error {
	if utils.MapFilterError(ctx, err) {
		return nil
	}

	for _, bad := range suggestionBadRequests {
		if errors.Is(err, bad) {
			return utils.BadRequest(ctx, err.Error())
		}
	}

	if errors.Is(err, suggestion.ErrNotFound) {
		return utils.NotFound(ctx, "suggestion not found")
	}

	return utils.InternalError(ctx, failure, err)
}

func (s *Service) listSuggestions(ctx fiber.Ctx) error {
	result, err := s.SuggestionService.List(ctx.Context(), ctx.Query("status"), utils.Page(ctx, suggestionListDefaultLimit))
	if err != nil {
		return suggestionError(ctx, err, "failed to list suggestions")
	}

	return ctx.JSON(result)
}

func (s *Service) getSuggestion(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.SuggestionService.Get(ctx.Context(), id)
	if err != nil {
		return suggestionError(ctx, err, "failed to load the suggestion")
	}

	return ctx.JSON(result)
}

func (s *Service) createSuggestion(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.SuggestionRequest](ctx)
	if !ok {
		return nil
	}

	id, err := s.SuggestionService.Create(ctx.Context(), utils.UserID(ctx), req)
	if err != nil {
		return suggestionError(ctx, err, "failed to send the suggestion")
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func (s *Service) setSuggestionStatus(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.SuggestionStatusRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.SuggestionService.SetStatus(ctx.Context(), utils.UserID(ctx), id, req.Status); err != nil {
		return suggestionError(ctx, err, "failed to change the suggestion")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}
