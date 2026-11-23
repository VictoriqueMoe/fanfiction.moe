package repository

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/role"
)

type (
	PermissionRepository interface {
		dao.PermissionDAO
	}

	permissionRepository struct {
		dao.PermissionDAO

		roles RoleRepository
		cache *cache.Manager
	}
)

func NewPermissionRepo(d dao.PermissionDAO, roles RoleRepository, c *cache.Manager) PermissionRepository {
	return &permissionRepository{PermissionDAO: d, roles: roles, cache: c}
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

	holders, err := r.roles.GetUsersByRoles(ctx, []role.Role{role.Role(s.RoleName)}, tx...)
	if err != nil {
		return fmt.Errorf("users holding role %s: %w", s.RoleName, err)
	}

	keys := make([]cache.Key, 0, len(holders)+1)
	keys = append(keys, cache.RolePermissions.Key())
	for _, holder := range holders {
		keys = append(keys, cache.User.Key(holder.String()))
	}
	invalidateAfterCommit(ctx, r.cache, tx, keys)

	return nil
}
