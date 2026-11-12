package repository

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	RoleRepository interface {
		dao.RoleDAO
	}

	roleRepository struct {
		dao.RoleDAO

		cache *cache.Manager
	}
)

func NewRoleRepo(d dao.RoleDAO, c *cache.Manager) RoleRepository {
	return &roleRepository{RoleDAO: d, cache: c}
}

func (r *roleRepository) GetRole(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) (role.Role, error) {
	load := func(ctx context.Context) (string, error) {
		rl, err := r.RoleDAO.GetRole(ctx, userID, tx...)

		return string(rl), err
	}

	cached, err := r.cache.Load(ctx, cache.UserRole.Key(userID.String()), load)
	if err != nil {
		return "", err
	}

	return role.Role(cached), nil
}

func (r *roleRepository) SetRole(ctx context.Context, s spec.UserRoleSpec, tx ...*sql.Tx) error {
	if err := r.RoleDAO.SetRole(ctx, s, tx...); err != nil {
		return err
	}

	invalidateAfterCommit(ctx, r.cache, tx, []cache.Key{cache.UserRole.Key(s.UserID.String()), cache.User.Key(s.UserID.String())})

	return nil
}

func (r *roleRepository) RemoveRole(ctx context.Context, s spec.UserRoleSpec, tx ...*sql.Tx) error {
	if err := r.RoleDAO.RemoveRole(ctx, s, tx...); err != nil {
		return err
	}

	invalidateAfterCommit(ctx, r.cache, tx, []cache.Key{cache.UserRole.Key(s.UserID.String()), cache.User.Key(s.UserID.String())})

	return nil
}
