package controllers

import (
	"errors"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	categoryCreateLimit = 20
	maxQueriedCategory  = 2
)

var (
	categoryBadRequests = []error{
		category.ErrUnknownMediaType,
		category.ErrEmptyName,
		category.ErrNameTooLong,
		category.ErrOverviewTooLong,
		category.ErrTooManyCategories,
		category.ErrCannotMerge,
	}
)

func (s *Service) getAllCategoryRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupBrowse,
		s.setupMediaTypeCategories,
		s.setupSearchCategories,
		s.setupGetCategory,
		s.setupCreateCategory,
		s.setupCreateUniverse,
		s.setupMyUniverses,
		s.setupMergeCategory,
		s.setupListCharacters,
		s.setupSearchCharacters,
		s.setupGetCharacter,
		s.setupCreateCharacter,
		s.setupMergeCharacter,
	}
}

func (s *Service) setupBrowse(r fiber.Router) {
	r.Get("/browse", s.optionalAuth(), s.browse)
}

func (s *Service) setupMediaTypeCategories(r fiber.Router) {
	r.Get("/media-types/:slug/categories", s.optionalAuth(), s.mediaTypeCategories)
}

func (s *Service) setupSearchCategories(r fiber.Router) {
	r.Get("/categories/search", s.searchCategories)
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

func (s *Service) setupMergeCategory(r fiber.Router) {
	r.Post("/categories/:id/merge", s.requirePerm(authz.PermWrangleCategories), s.mergeCategory)
}

func (s *Service) setupListCharacters(r fiber.Router) {
	r.Get("/characters", s.listCharacters)
}

func (s *Service) setupSearchCharacters(r fiber.Router) {
	r.Get("/characters/search", s.searchCharacters)
}

func (s *Service) setupGetCharacter(r fiber.Router) {
	r.Get("/characters/:id", s.getCharacter)
}

func (s *Service) getCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.CategoryService.GetCharacter(ctx.Context(), id)
	if err != nil {
		return categoryError(ctx, err, "failed to get character")
	}

	return ctx.JSON(result)
}

func (s *Service) setupCreateCharacter(r fiber.Router) {
	r.Post("/categories/:id/characters", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitCreateCategory, categoryCreateLimit, middleware.ByUser), s.createCharacter)
}

func (s *Service) setupMergeCharacter(r fiber.Router) {
	r.Post("/characters/:id/merge", s.requirePerm(authz.PermWrangleCategories), s.mergeCharacter)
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
	if errors.Is(err, category.ErrNotUniverseOwner) || errors.Is(err, category.ErrForbidden) {
		return utils.Forbidden(ctx, err.Error())
	}
	if errors.Is(err, category.ErrNotFound) || errors.Is(err, category.ErrCharacterNotFound) {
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

func (s *Service) searchCategories(ctx fiber.Ctx) error {
	matches, err := s.CategoryService.Search(ctx.Context(), ctx.Query("q"), ctx.Query("kind"), ctx.Query("media_type"))
	if err != nil {
		return categoryError(ctx, err, "failed to search categories")
	}

	return ctx.JSON(fiber.Map{"categories": matches})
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

func (s *Service) mergeCategory(ctx fiber.Ctx) error {
	sourceID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.MergeRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.Merge(ctx.Context(), utils.UserID(ctx), sourceID, req.IntoID); err != nil {
		return categoryError(ctx, err, "failed to merge the fandom")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) listCharacters(ctx fiber.Ctx) error {
	categoryIDs, ok := utils.UUIDListQuery(ctx, "category_ids", maxQueriedCategory)
	if !ok {
		return nil
	}

	characters, err := s.CategoryService.ListCharacters(ctx.Context(), categoryIDs)
	if err != nil {
		return categoryError(ctx, err, "failed to list characters")
	}

	return ctx.JSON(fiber.Map{"characters": characters})
}

func (s *Service) searchCharacters(ctx fiber.Ctx) error {
	categoryIDs, ok := utils.UUIDListQuery(ctx, "category_ids", maxQueriedCategory)
	if !ok {
		return nil
	}

	matches, err := s.CategoryService.SearchCharacters(ctx.Context(), categoryIDs, ctx.Query("q"))
	if err != nil {
		return categoryError(ctx, err, "failed to search characters")
	}

	return ctx.JSON(fiber.Map{"characters": matches})
}

func (s *Service) createCharacter(ctx fiber.Ctx) error {
	categoryID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.CreateCharacterRequest](ctx)
	if !ok {
		return nil
	}

	result, err := s.CategoryService.CreateCharacter(ctx.Context(), utils.UserID(ctx), categoryID, req)
	if err != nil {
		return categoryError(ctx, err, "failed to add the character")
	}

	return ctx.Status(fiber.StatusCreated).JSON(result)
}

func (s *Service) mergeCharacter(ctx fiber.Ctx) error {
	sourceID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.MergeRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.MergeCharacter(ctx.Context(), utils.UserID(ctx), sourceID, req.IntoID); err != nil {
		return categoryError(ctx, err, "failed to merge the character")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}
