package block

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

type (
	Service interface {
		Block(ctx context.Context, blockerID uuid.UUID, blockedID uuid.UUID) error
		Unblock(ctx context.Context, blockerID uuid.UUID, blockedID uuid.UUID) error
		IsBlocked(ctx context.Context, blockerID uuid.UUID, blockedID uuid.UUID) (bool, error)
		IsBlockedEither(ctx context.Context, userA uuid.UUID, userB uuid.UUID) (bool, error)
		GetBlockedIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
		GetBlockedUsers(ctx context.Context, blockerID uuid.UUID) ([]model.BlockedUser, error)
	}

	service struct {
		blockRepo repository.BlockRepository
		roleRepo  repository.RoleRepository
	}
)

func NewService(blockRepo repository.BlockRepository, roleRepo repository.RoleRepository) Service {
	return &service{
		blockRepo: blockRepo,
		roleRepo:  roleRepo,
	}
}

func (s *service) Block(ctx context.Context, blockerID uuid.UUID, blockedID uuid.UUID) error {
	if blockerID == blockedID {
		return ErrCannotBlockSelf
	}

	r, err := s.roleRepo.GetRole(ctx, blockedID)
	if err != nil {
		return fmt.Errorf("check target role: %w", err)
	}
	if r.IsSiteStaff() {
		return ErrCannotBlockStaff
	}

	return s.blockRepo.Block(ctx, spec.BlockSpec{BlockerID: blockerID, BlockedID: blockedID})
}

func (s *service) Unblock(ctx context.Context, blockerID uuid.UUID, blockedID uuid.UUID) error {
	return s.blockRepo.Unblock(ctx, spec.BlockSpec{BlockerID: blockerID, BlockedID: blockedID})
}

func (s *service) IsBlocked(ctx context.Context, blockerID uuid.UUID, blockedID uuid.UUID) (bool, error) {
	return s.blockRepo.IsBlocked(ctx, spec.BlockSpec{BlockerID: blockerID, BlockedID: blockedID})
}

func (s *service) IsBlockedEither(ctx context.Context, userA uuid.UUID, userB uuid.UUID) (bool, error) {
	return s.blockRepo.IsBlockedEither(ctx, spec.BlockPairSpec{UserA: userA, UserB: userB})
}

func (s *service) GetBlockedIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	if userID == uuid.Nil {
		return nil, nil
	}
	return s.blockRepo.GetBlockedIDs(ctx, userID)
}

func (s *service) GetBlockedUsers(ctx context.Context, blockerID uuid.UUID) ([]model.BlockedUser, error) {
	return s.blockRepo.GetBlockedUsers(ctx, blockerID)
}
