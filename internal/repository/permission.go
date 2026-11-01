package repository

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"
)

type (
	PermissionRepository interface {
		dao.PermissionDAO
	}

	permissionRepository struct {
		dao.PermissionDAO

		cache *cache.Manager
	}
)

func NewPermissionRepo(d dao.PermissionDAO, c *cache.Manager) PermissionRepository {
	return &permissionRepository{PermissionDAO: d, cache: c}
}

func (r *permissionRepository) GetRolePermissions(ctx context.Context, tx ...*sql.Tx) (map[string][]string, error) {
	load := func(ctx context.Context) (map[string][]string, error) {
		return r.PermissionDAO.GetRolePermissions(ctx, tx...)
	}

	return r.cache.Load(ctx, cache.RolePermissions.Key(), load)
}

func (r *permissionRepository) SetRolePermissions(ctx context.Context, s spec.RolePermissionsUpdate, tx ...*sql.Tx) error {
	if err := r.PermissionDAO.SetRolePermissions(ctx, s, tx...); err != nil {
		return err
	}

	if err := r.cache.Del(ctx, cache.RolePermissions.Key()); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("role", s.RoleName).Msg("failed to invalidate role permission cache after write")
	}

	return nil
}
