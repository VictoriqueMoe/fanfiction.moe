package controllers

import (
	"errors"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/dto"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func (s *Service) getAllBlockRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupBlockUser,
		s.setupUnblockUser,
		s.setupGetBlockStatus,
		s.setupListBlockedUsers,
	}
}

func (s *Service) setupBlockUser(r fiber.Router) {
	r.Post("/users/:id/block", s.requireAuth(), s.blockUser)
}

func (s *Service) setupUnblockUser(r fiber.Router) {
	r.Delete("/users/:id/block", s.requireAuth(), s.unblockUser)
}

func (s *Service) setupGetBlockStatus(r fiber.Router) {
	r.Get("/users/:id/block-status", s.optionalAuth(), s.getBlockStatus)
}

func (s *Service) setupListBlockedUsers(r fiber.Router) {
	r.Get("/blocked-users", s.requireAuth(), s.listBlockedUsers)
}

func (s *Service) listBlockedUsers(ctx fiber.Ctx) error {
	userID := utils.UserID(ctx)
	users, err := s.BlockService.GetBlockedUsers(ctx.Context(), userID)
	if err != nil {
		return utils.InternalError(ctx, "failed to list blocked users", err)
	}

	result := make([]dto.BlockedUserResponse, len(users))
	for i, u := range users {
		result[i] = dto.BlockedUserResponse{
			ID:          u.ID,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			AvatarURL:   u.AvatarURL,
			BlockedAt:   u.BlockedAt,
		}
	}

	return ctx.JSON(dto.BlockedUsersResponse{Users: result})
}

func (s *Service) blockUser(ctx fiber.Ctx) error {
	targetID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	userID := utils.UserID(ctx)
	if err := s.BlockService.Block(ctx.Context(), userID, targetID); err != nil {
		if errors.Is(err, block.ErrCannotBlockSelf) {
			return utils.BadRequest(ctx, err.Error())
		}
		if errors.Is(err, block.ErrCannotBlockStaff) {
			return utils.Forbidden(ctx, err.Error())
		}
		return utils.InternalError(ctx, "failed to block user", err)
	}
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) unblockUser(ctx fiber.Ctx) error {
	targetID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	userID := utils.UserID(ctx)
	if err := s.BlockService.Unblock(ctx.Context(), userID, targetID); err != nil {
		return utils.InternalError(ctx, "failed to unblock user", err)
	}
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (s *Service) getBlockStatus(ctx fiber.Ctx) error {
	targetID, ok := utils.ParseID(ctx)
	if !ok {
		return nil
	}

	userID := utils.UserID(ctx)
	if userID == uuid.Nil {
		return ctx.JSON(dto.BlockStatusResponse{})
	}

	blocked, err := s.BlockService.IsBlocked(ctx.Context(), userID, targetID)
	if err != nil {
		return utils.InternalError(ctx, "failed to check block status", err)
	}

	blockedBy, err := s.BlockService.IsBlocked(ctx.Context(), targetID, userID)
	if err != nil {
		return utils.InternalError(ctx, "failed to check block status", err)
	}

	return ctx.JSON(dto.BlockStatusResponse{Blocking: blocked, BlockedBy: blockedBy})
}
