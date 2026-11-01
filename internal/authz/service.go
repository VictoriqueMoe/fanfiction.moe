package authz

import (
	"context"
	"slices"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
)

type (
	Service interface {
		Can(ctx context.Context, userID uuid.UUID, perm Permission) bool
		EffectivePermissions(ctx context.Context, userID uuid.UUID) []Permission
		IsBanned(ctx context.Context, userID uuid.UUID) bool
		IsRestrictedNewAccount(ctx context.Context, userID uuid.UUID) bool
	}

	service struct {
		roleRepo    repository.RoleRepository
		userRepo    repository.UserRepository
		permRepo    repository.PermissionRepository
		settingsSvc settings.Service
	}
)

func NewService(roleRepo repository.RoleRepository, userRepo repository.UserRepository, permRepo repository.PermissionRepository, settingsSvc settings.Service) Service {
	return &service{roleRepo: roleRepo, userRepo: userRepo, permRepo: permRepo, settingsSvc: settingsSvc}
}

func (s *service) IsRestrictedNewAccount(ctx context.Context, userID uuid.UUID) bool {
	hours := s.settingsSvc.GetInt(ctx, config.SettingNewAccountHours)
	if hours <= 0 {
		return false
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to look up the account age, the new account restriction is not being applied")
		return false
	}

	if user == nil {
		return false
	}

	return user.IsRestrictedNewAccount(hours)
}

func (s *service) IsBanned(ctx context.Context, userID uuid.UUID) bool {
	banned, err := s.userRepo.IsBanned(ctx, userID)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to check ban status, treating the account as restricted")
		return true
	}
	return banned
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

func (s *service) EffectivePermissions(ctx context.Context, userID uuid.UUID) []Permission {
	if userID == uuid.Nil {
		return nil
	}

	r, err := s.roleRepo.GetRole(ctx, userID)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to get role for effective permissions")
		return nil
	}

	if IsImmutableRole(r) {
		granted := make([]Permission, 0, len(permissionCatalogue))
		for _, def := range permissionCatalogue {
			granted = append(granted, def.Permission)
		}

		return granted
	}

	if !IsEditableSystemRole(r) {
		return nil
	}

	table, err := s.permRepo.GetRolePermissions(ctx)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("failed to load role permissions")
		return nil
	}

	fromRole := make(map[string]struct{})
	for _, perm := range table[string(r)] {
		fromRole[perm] = struct{}{}
	}

	var result []Permission
	for _, def := range permissionCatalogue {
		if def.Scope == ScopeRestricted {
			continue
		}

		if _, ok := fromRole[string(def.Permission)]; ok {
			result = append(result, def.Permission)
		}
	}

	return result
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
