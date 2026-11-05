package controllers

import (
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"

	"github.com/gofiber/fiber/v3"
)

const (
	wranglingPageSize = 20
)

func (s *Service) getAllWranglingRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupListWranglingCategories,
		s.setupListWranglingCharacters,
		s.setupApproveCategory,
		s.setupRenameCategory,
		s.setupSetCategoryMediaType,
		s.setupRejectCategory,
		s.setupApproveCharacter,
		s.setupRenameCharacter,
		s.setupMoveCharacter,
		s.setupRejectCharacter,
	}
}

func (s *Service) setupListWranglingCategories(r fiber.Router) {
	r.Get("/wrangling/categories", s.requirePerm(authz.PermWrangleCategories), s.listWranglingCategories)
}

func (s *Service) setupListWranglingCharacters(r fiber.Router) {
	r.Get("/wrangling/characters", s.requirePerm(authz.PermWrangleCategories), s.listWranglingCharacters)
}

func (s *Service) setupApproveCategory(r fiber.Router) {
	r.Post("/categories/:id/approve", s.requirePerm(authz.PermWrangleCategories), s.approveCategory)
}

func (s *Service) setupRenameCategory(r fiber.Router) {
	r.Put("/categories/:id/name", s.requirePerm(authz.PermWrangleCategories), s.renameCategory)
}

func (s *Service) setupSetCategoryMediaType(r fiber.Router) {
	r.Put("/categories/:id/media-type", s.requirePerm(authz.PermWrangleCategories), s.setCategoryMediaType)
}

func (s *Service) setupRejectCategory(r fiber.Router) {
	r.Post("/categories/:id/reject", s.requirePerm(authz.PermWrangleCategories), s.rejectCategory)
}

func (s *Service) setupApproveCharacter(r fiber.Router) {
	r.Post("/characters/:id/approve", s.requirePerm(authz.PermWrangleCategories), s.approveCharacter)
}

func (s *Service) setupRenameCharacter(r fiber.Router) {
	r.Put("/characters/:id/name", s.requirePerm(authz.PermWrangleCategories), s.renameCharacter)
}

func (s *Service) setupMoveCharacter(r fiber.Router) {
	r.Put("/characters/:id/category", s.requirePerm(authz.PermWrangleCategories), s.moveCharacter)
}

func (s *Service) setupRejectCharacter(r fiber.Router) {
	r.Post("/characters/:id/reject", s.requirePerm(authz.PermWrangleCategories), s.rejectCharacter)
}

func (s *Service) listWranglingCategories(ctx fiber.Ctx) error {
	result, err := s.CategoryService.ListWranglingCategories(ctx.Context(), utils.UserID(ctx), utils.Page(ctx, wranglingPageSize))
	if err != nil {
		return categoryError(ctx, err, "failed to list fandoms waiting for review")
	}

	return ctx.JSON(result)
}

func (s *Service) listWranglingCharacters(ctx fiber.Ctx) error {
	result, err := s.CategoryService.ListWranglingCharacters(ctx.Context(), utils.UserID(ctx), utils.Page(ctx, wranglingPageSize))
	if err != nil {
		return categoryError(ctx, err, "failed to list characters waiting for review")
	}

	return ctx.JSON(result)
}

func (s *Service) approveCategory(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.ApproveCategory(ctx.Context(), utils.UserID(ctx), id); err != nil {
		return categoryError(ctx, err, "failed to approve the fandom")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) renameCategory(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.RenameRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.RenameCategory(ctx.Context(), utils.UserID(ctx), id, req.Name); err != nil {
		return categoryError(ctx, err, "failed to rename the fandom")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) setCategoryMediaType(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.MediaTypeRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.SetMediaType(ctx.Context(), utils.UserID(ctx), id, req.MediaType); err != nil {
		return categoryError(ctx, err, "failed to change the media type")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) rejectCategory(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.RejectCategoryRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.RejectCategory(ctx.Context(), utils.UserID(ctx), id, req.MoveToID); err != nil {
		return categoryError(ctx, err, "failed to reject the fandom")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) approveCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.ApproveCharacter(ctx.Context(), utils.UserID(ctx), id); err != nil {
		return categoryError(ctx, err, "failed to approve the character")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) renameCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.RenameRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.RenameCharacter(ctx.Context(), utils.UserID(ctx), id, req.Name); err != nil {
		return categoryError(ctx, err, "failed to rename the character")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) moveCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	req, ok := utils.BindJSON[dto.MoveCharacterRequest](ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.MoveCharacter(ctx.Context(), utils.UserID(ctx), id, req.CategoryID); err != nil {
		return categoryError(ctx, err, "failed to move the character")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) rejectCharacter(ctx fiber.Ctx) error {
	id, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	if err := s.CategoryService.RejectCharacter(ctx.Context(), utils.UserID(ctx), id); err != nil {
		return categoryError(ctx, err, "failed to reject the character")
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}
