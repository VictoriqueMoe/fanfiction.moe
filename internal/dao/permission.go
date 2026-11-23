package dao

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	PermissionDAO interface {
		GetRolePermissions(ctx context.Context, tx ...*sql.Tx) (map[string][]string, error)
		SetRolePermissions(ctx context.Context, s spec.RolePermissionsUpdate, tx ...*sql.Tx) error
		ListPermissions(ctx context.Context, tx ...*sql.Tx) ([]model.Permission, error)
		ListAssignablePermissions(ctx context.Context, tx ...*sql.Tx) ([]model.Permission, error)
	}

	permissionDAO struct {
		db *sql.DB
	}
)

func (r *permissionDAO) ListPermissions(ctx context.Context, tx ...*sql.Tx) ([]model.Permission, error) {
	rows, err := genQueries(r.db, tx).ListPermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}

	return toPermissionModels(rows), nil
}

func (r *permissionDAO) ListAssignablePermissions(ctx context.Context, tx ...*sql.Tx) ([]model.Permission, error) {
	rows, err := genQueries(r.db, tx).ListAssignablePermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list assignable permissions: %w", err)
	}

	return toPermissionModels(rows), nil
}

func toPermissionModels(rows []sqlcgen.Permission) []model.Permission {
	permissions := make([]model.Permission, len(rows))
	for i, row := range rows {
		permissions[i] = model.Permission{Name: row.Name, Label: row.Label, Restricted: row.Restricted}
	}

	return permissions
}

func (r *permissionDAO) GetRolePermissions(ctx context.Context, tx ...*sql.Tx) (map[string][]string, error) {
	rows, err := genQueries(r.db, tx).ListRolePermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("get role permissions: %w", err)
	}

	groups := make(map[string][]string)
	for _, row := range rows {
		groups[row.Role] = append(groups[row.Role], row.Permission)
	}

	return groups, nil
}

func (r *permissionDAO) SetRolePermissions(ctx context.Context, s spec.RolePermissionsUpdate, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		if err := queries.DeleteRolePermissions(ctx, s.RoleName); err != nil {
			return fmt.Errorf("clear role permissions: %w", err)
		}

		for _, perm := range s.Permissions {
			err := queries.InsertRolePermission(ctx, sqlcgen.InsertRolePermissionParams{
				Role:       s.RoleName,
				Permission: perm,
			})
			if err != nil {
				return fmt.Errorf("insert role permission: %w", err)
			}
		}

		return nil
	})
}
