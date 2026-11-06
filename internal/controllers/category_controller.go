package controllers

import (
	"errors"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/category/character"
	"fanfiction.moe/internal/category/wrangling"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	categoryCreateLimit = 20
)

var (
	categoryBadRequests = []error{
		category.ErrUnknownMediaType,
		category.ErrEmptyName,
		category.ErrNameTooLong,
		category.ErrOverviewTooLong,
		character.ErrTooManyCategories,
		wrangling.ErrCannotMerge,
		wrangling.ErrAlreadyReviewed,
		wrangling.ErrBadTarget,
		wrangling.ErrNotWranglable,
	}
)

func (s *Service) getAllCategoryRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupBrowse,
		s.setupMediaTypeCategories,
		s.setupGetCategory,
		s.setupCreateCategory,
		s.setupCreateUniverse,
		s.setupMyUniverses,
	}
}

func (s *Service) setupBrowse(r fiber.Router) {
	r.Get("/browse", s.optionalAuth(), s.browse)
}

func (s *Service) setupMediaTypeCategories(r fiber.Router) {
	r.Get("/media-types/:slug/categories", s.optionalAuth(), s.mediaTypeCategories)
}

func (s *Service) setupGetCategory(r fiber.Router) {
	r.Get("/categories/:id", s.getCategory)
}

func (s *Service) setupCreateCategory(r fiber.Router) {
	r.Post("/categories", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitCreateCategory, categoryCreateLimit, middleware.ByUser), s.createCategory)
}

func (s *Service) setupCreateUniverse(r fiber.Router) {
	r.Post("/universes", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitCreateCategory, categoryCreateLimit, middleware.ByUser), s.createUniverse)
}

func (s *Service) setupMyUniverses(r fiber.Router) {
	r.Get("/me/universes", s.requireAuth(), s.myUniverses)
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
	if errors.Is(err, character.ErrNotUniverseOwner) || errors.Is(err, wrangling.ErrForbidden) {
		return utils.Forbidden(ctx, err.Error())
	}
	if errors.Is(err, category.ErrNotFound) || errors.Is(err, character.ErrNotFound) {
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
	result, err := s.CategoryService.ListByMediaType(ctx.Context(), ctx.Params("slug"), utils.UserID(ctx) != uuid.Nil)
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

	result, err := s.CategoryService.Get(ctx.Context(), id)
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

	return ctx.Status(fiber.StatusCreated).JSON(result)
}

func (s *Service) createUniverse(ctx fiber.Ctx) error {
	req, ok := utils.BindJSON[dto.CreateUniverseRequest](ctx)
	if !ok {
		return nil
	}

	result, err := s.CategoryService.CreateUniverse(ctx.Context(), utils.UserID(ctx), req)
	if err != nil {
		return categoryError(ctx, err, "failed to create the universe")
	}

	return ctx.Status(fiber.StatusCreated).JSON(result)
}

func (s *Service) myUniverses(ctx fiber.Ctx) error {
	universes, err := s.CategoryService.ListMyUniverses(ctx.Context(), utils.UserID(ctx))
	if err != nil {
		return categoryError(ctx, err, "failed to list your universes")
	}

	return ctx.JSON(fiber.Map{"universes": universes})
}
