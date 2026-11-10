package controllers

import (
	"errors"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

var (
	categoryBadRequests = []error{
		category.ErrUnknownMediaType,
		category.ErrEmptyName,
		category.ErrNameTooLong,
	}
)

func (s *Service) getAllCategoryRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupBrowse,
		s.setupMediaTypeCategories,
		s.setupGetCategory,
		s.setupCheckCategory,
		s.setupMyCategories,
	}
}

func (s *Service) setupCheckCategory(r fiber.Router) {
	r.Post("/categories/check", s.requireAuth(), s.checkCategory)
}

func (s *Service) setupMyCategories(r fiber.Router) {
	r.Get("/me/categories", s.requireAuth(), s.myCategories)
}

func (s *Service) setupBrowse(r fiber.Router) {
	r.Get("/browse", s.optionalAuth(), s.browse)
}

func (s *Service) setupMediaTypeCategories(r fiber.Router) {
	r.Get("/media-types/:slug/categories", s.optionalAuth(), s.mediaTypeCategories)
}

func (s *Service) setupGetCategory(r fiber.Router) {
	r.Get("/categories/:id", s.optionalAuth(), s.getCategory)
}

func categoryError(ctx fiber.Ctx, err error, failure string) error {
	if utils.MapFilterError(ctx, err) {
		return nil
	}

	for _, bad := range categoryBadRequests {
		if errors.Is(err, bad) {
			return utils.BadRequest(ctx, err.Error())
		}
	}

	if errors.Is(err, category.ErrAlreadyExists) {
		return utils.Conflict(ctx, err.Error())
	}
	if errors.Is(err, category.ErrNotFound) {
		return utils.NotFound(ctx, err.Error())
	}

	return utils.InternalError(ctx, failure, err)
}

func (s *Service) checkCategory(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.CreateCategoryRequest](ctx)
	if !ok {
		return nil
	}

	_, existing, err := s.CategoryService.CheckNewMedia(ctx.Context(), utils.UserID(ctx), req)
	if err != nil {
		return categoryError(ctx, err, "failed to check the fandom")
	}

	if existing == nil {
		return ctx.SendStatus(fiber.StatusNoContent)
	}

	return ctx.JSON(existing)
}

func (s *Service) browse(ctx fiber.Ctx) error {
	result, err := s.CategoryService.Browse(ctx.Context(), utils.UserID(ctx) != uuid.Nil)
	if err != nil {
		return categoryError(ctx, err, "failed to load browse")
	}

	return ctx.JSON(result)
}

func (s *Service) mediaTypeCategories(ctx fiber.Ctx) error {
	query := dto.MediaTypeCategoriesQuery{Letter: ctx.Query("letter"), Sort: ctx.Query("sort"), Direction: ctx.Query("dir"), Search: utils.SearchTerm(ctx)}

	result, err := s.CategoryService.ListByMediaType(ctx.Context(), ctx.Params("slug"), utils.UserID(ctx) != uuid.Nil, query, utils.Page(ctx, bounds.DefaultLimit))
	if errors.Is(err, category.ErrUnknownMediaType) {
		return utils.NotFound(ctx, err.Error())
	}
	if err != nil {
		return categoryError(ctx, err, "failed to list categories")
	}

	return ctx.JSON(result)
}

func (s *Service) getCategory(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.CategoryService.Get(ctx.Context(), id, utils.UserID(ctx))
	if err != nil {
		return categoryError(ctx, err, "failed to get category")
	}

	return ctx.JSON(result)
}

func (s *Service) myCategories(ctx fiber.Ctx) error {
	categories, err := s.CategoryService.ListWrittenBy(ctx.Context(), utils.UserID(ctx), utils.Page(ctx, bounds.DefaultLimit))
	if err != nil {
		return categoryError(ctx, err, "failed to list the fandoms you have written in")
	}

	return ctx.JSON(fiber.Map{"categories": categories})
}
