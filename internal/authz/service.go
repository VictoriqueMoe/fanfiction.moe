package authz

import (
	"context"
	"fmt"
	"slices"

	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	Service interface {
		Can(ctx context.Context, userID uuid.UUID, perm Permission) bool
		UsersWithPermission(ctx context.Context, perm Permission) ([]uuid.UUID, error)
	}

	service struct {
		roleRepo repository.RoleRepository
		permRepo repository.PermissionRepository
	}
)

func NewService(roleRepo repository.RoleRepository, permRepo repository.PermissionRepository) Service {
	return &service{roleRepo: roleRepo, permRepo: permRepo}
}

func (s *service) Can(ctx context.Context, userID uuid.UUID, perm Permission) bool {
	if userID == uuid.Nil {
		return false
	}

	r, err := s.roleRepo.GetRole(ctx, userID)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to get role for permission check")
		return false
	}

	if IsImmutableRole(r) {
		return true
	}

	return s.systemRoleGrants(ctx, r, perm)
}

func (s *service) UsersWithPermission(ctx context.Context, perm Permission) ([]uuid.UUID, error) {
	roles := ImmutableRoles()

	if IsRoleAssignable(perm) {
		table, err := s.permRepo.GetRolePermissions(ctx)
		if err != nil {
			return nil, fmt.Errorf("load role permissions: %w", err)
		}

		for _, r := range EditableSystemRoles() {
			if slices.Contains(table[string(r)], string(perm)) {
				roles = append(roles, r)
			}
		}
	}

	users, err := s.roleRepo.GetUsersByRoles(ctx, roles)
	if err != nil {
		return nil, fmt.Errorf("users with permission %s: %w", perm, err)
	}

	return users, nil
}

func (s *service) systemRoleGrants(ctx context.Context, r role.Role, perm Permission) bool {
	if !IsEditableSystemRole(r) {
		return false
	}

	if !IsRoleAssignable(perm) {
		return false
	}

	table, err := s.permRepo.GetRolePermissions(ctx)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("failed to load role permissions")
		return false
	}

	return slices.Contains(table[string(r)], string(perm))
}
