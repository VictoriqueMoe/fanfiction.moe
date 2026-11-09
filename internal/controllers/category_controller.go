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
		s.setupCreateCategory,
	}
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

func (s *Service) setupCreateCategory(r fiber.Router) {
	r.Post("/categories", s.requireAuth(), s.createCategory)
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

func (s *Service) createCategory(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.CreateCategoryRequest](ctx)
	if !ok {
		return nil
	}

	result, err := s.CategoryService.CreateMedia(ctx.Context(), utils.UserID(ctx), req)
	if err != nil {
		return categoryError(ctx, err, "failed to add the fandom")
	}

	if result.AlreadyExisted {
		return ctx.JSON(result)
	}

	return ctx.Status(fiber.StatusCreated).JSON(result)
}
