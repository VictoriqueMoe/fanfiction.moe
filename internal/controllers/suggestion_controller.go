package controllers

import (
	"context"
	"errors"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/suggestion"
	"fanfiction.moe/internal/upload"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	suggestionListDefaultLimit = 20
)

var (
	suggestionBadRequests = []error{
		suggestion.ErrEmptyBody,
		suggestion.ErrBodyTooLong,
		suggestion.ErrUnknownStatus,
	}
)

func (s *Service) getAllSuggestionRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListSuggestions,
		s.setupGetSuggestion,
		s.setupCreateSuggestion,
		s.setupUpdateSuggestion,
		s.setupSetSuggestionStatus,
		s.setupSuggestionComments,
	}
}

func (s *Service) setupSuggestionComments(r fiber.Router) {
	r.Get("/suggestions/:id/comments", s.optionalAuth(), s.listSuggestionComments)
	r.Get("/suggestions/:id/comments/:commentId/likes", s.optionalAuth(), s.commentLikers(s.SuggestionService.ListCommentLikers, suggestionError))
	r.Post("/suggestions/:id/comments", s.requireAuth(), s.limitUploads(), s.createSuggestionComment)
}

func (s *Service) listSuggestionComments(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.SuggestionService.ListComments(ctx.Context(), id, utils.UserID(ctx), utils.Page(ctx, fanficListDefaultLimit))
	if err != nil {
		return suggestionError(ctx, err, "failed to list comments")
	}

	return ctx.JSON(result)
}

func (s *Service) createSuggestionComment(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	userID := utils.UserID(ctx)

	return handleCreateComment(ctx, s.UploadService, func(c context.Context, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
		return s.SuggestionService.CreateComment(c, id, userID, req, files)
	}, []errorResponse{
		{err: suggestion.ErrNotFound, respond: utils.NotFound, message: "suggestion not found"},
	})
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

func (s *Service) setupUpdateSuggestion(r fiber.Router) {
	r.Put("/suggestions/:id", s.requireAuth(), s.updateSuggestion)
}

func (s *Service) updateSuggestion(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.SuggestionRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.SuggestionService.Update(ctx.Context(), utils.UserID(ctx), id, req); err != nil {
		return suggestionError(ctx, err, "failed to save the suggestion")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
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

	if errors.Is(err, suggestion.ErrNotAuthor) {
		return utils.Forbidden(ctx, err.Error())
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
