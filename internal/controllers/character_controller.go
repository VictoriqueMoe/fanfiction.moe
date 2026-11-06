package controllers

import (
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

const (
	maxQueriedCategory = 2
)

func (s *Service) getAllCharacterRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListCharacters,
		s.setupGetCharacter,
		s.setupCreateCharacter,
	}
}

func (s *Service) setupListCharacters(r fiber.Router) {
	r.Get("/characters", s.listCharacters)
}

func (s *Service) setupGetCharacter(r fiber.Router) {
	r.Get("/characters/:id", s.getCharacter)
}

func (s *Service) setupCreateCharacter(r fiber.Router) {
	r.Post("/categories/:id/characters", s.requireAuth(), s.RateLimiter.Limit(cache.RateLimitCreateCategory, categoryCreateLimit, middleware.ByUser), s.createCharacter)
}

func (s *Service) listCharacters(ctx fiber.Ctx) error {
	categoryIDs, ok := utils.UUIDListQuery(ctx, "category_ids", maxQueriedCategory)
	if !ok {
		return nil
	}

	characters, err := s.CharacterService.List(ctx.Context(), categoryIDs)
	if err != nil {
		return categoryError(ctx, err, "failed to list characters")
	}

	return ctx.JSON(fiber.Map{"characters": characters})
}

func (s *Service) getCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	result, err := s.CharacterService.Get(ctx.Context(), id)
	if err != nil {
		return categoryError(ctx, err, "failed to get character")
	}

	return ctx.JSON(result)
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

	result, err := s.CharacterService.Create(ctx.Context(), utils.UserID(ctx), categoryID, req)
	if err != nil {
		return categoryError(ctx, err, "failed to add the character")
	}

	return ctx.Status(fiber.StatusCreated).JSON(result)
}
