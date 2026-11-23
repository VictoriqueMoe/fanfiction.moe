package admin

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

var (
	editableRoleLabels = map[role.Role]string{
		role.RoleModerator: "Moderator",
		role.RoleWrangler:  "Wrangler",
	}
)

func (s *service) GetPermissionSettings(ctx context.Context) (*dto.PermissionSettingsResponse, error) {
	assignable, err := s.permissionRepo.ListAssignablePermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list assignable permissions: %w", err)
	}

	permissions := make([]dto.PermissionCatalogueItem, len(assignable))
	for i, def := range assignable {
		permissions[i] = dto.PermissionCatalogueItem{
			Permission: def.Name,
			Label:      def.Label,
		}
	}

	rolePerms, err := s.permissionRepo.GetRolePermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("get role permissions: %w", err)
	}

	editable := authz.EditableSystemRoles()
	roles := make([]dto.RolePermissionsItem, len(editable))
	for i, r := range editable {
		roles[i] = dto.RolePermissionsItem{
			Role:        string(r),
			Label:       editableRoleLabels[r],
			Permissions: sortedPermissions(rolePerms[string(r)]),
		}
	}

	return &dto.PermissionSettingsResponse{
		Permissions: permissions,
		Roles:       roles,
	}, nil
}

func (s *service) UpdateRolePermissions(ctx context.Context, actorID uuid.UUID, roleName string, perms []string) error {
	target := role.Role(strings.TrimSpace(roleName))

	if authz.IsImmutableRole(target) {
		return ErrImmutableRole
	}

	if !authz.IsEditableSystemRole(target) {
		return ErrUnknownRole
	}

	known, err := s.permissionRepo.ListPermissions(ctx)
	if err != nil {
		return fmt.Errorf("list permissions: %w", err)
	}

	clean, err := normalisePermissions(perms, known)
	if err != nil {
		return err
	}

	if err := s.permissionRepo.SetRolePermissions(ctx, spec.RolePermissionsUpdate{RoleName: string(target), Permissions: clean}); err != nil {
		return fmt.Errorf("set role permissions: %w", err)
	}

	s.auditDetails(ctx, actorID, audit.ActionUpdateRolePermissions, audit.TargetRole, string(target), strings.Join(clean, ","))

	return nil
}

func normalisePermissions(perms []string, known []model.Permission) ([]string, error) {
	restricted := make(map[string]bool, len(known))
	for _, def := range known {
		restricted[def.Name] = def.Restricted
	}

	seen := make(map[string]struct{}, len(perms))
	clean := make([]string, 0, len(perms))

	for _, raw := range perms {
		perm := strings.TrimSpace(raw)

		reserved, ok := restricted[perm]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownPermission, raw)
		}

		if reserved {
			return nil, fmt.Errorf("%w: %q", ErrRestrictedPermission, raw)
		}

		if _, dupe := seen[perm]; dupe {
			continue
		}

		seen[perm] = struct{}{}
		clean = append(clean, perm)
	}

	slices.Sort(clean)

	return clean, nil
}

func sortedPermissions(perms []string) []string {
	result := slices.Clone(perms)
	slices.Sort(result)

	if result == nil {
		return []string{}
	}

	return result
}
