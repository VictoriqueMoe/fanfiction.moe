package admin

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

var (
	editableRoleLabels = map[role.Role]string{
		authz.RoleModerator: "Moderator",
		authz.RoleWrangler:  "Wrangler",
	}
)

func (s *service) GetPermissionSettings(ctx context.Context) (*dto.PermissionSettingsResponse, error) {
	catalogue := authz.RoleAssignablePermissions()
	permissions := make([]dto.PermissionCatalogueItem, len(catalogue))
	for i, def := range catalogue {
		permissions[i] = dto.PermissionCatalogueItem{
			Permission: string(def.Permission),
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

	clean, err := normalisePermissions(perms)
	if err != nil {
		return err
	}

	if err := s.permissionRepo.SetRolePermissions(ctx, spec.RolePermissionsUpdate{RoleName: string(target), Permissions: clean}); err != nil {
		return fmt.Errorf("set role permissions: %w", err)
	}

	s.auditDetails(ctx, actorID, audit.ActionUpdateRolePermissions, audit.TargetRole, string(target), strings.Join(clean, ","))

	return nil
}

func normalisePermissions(perms []string) ([]string, error) {
	seen := make(map[string]struct{}, len(perms))
	clean := make([]string, 0, len(perms))

	for _, raw := range perms {
		perm := authz.Permission(strings.TrimSpace(raw))

		if perm == authz.PermAll || !authz.IsKnownPermission(perm) {
			return nil, fmt.Errorf("%w: %q", ErrUnknownPermission, raw)
		}

		if !authz.IsRoleAssignable(perm) {
			return nil, fmt.Errorf("%w: %q", ErrRestrictedPermission, raw)
		}

		if _, dupe := seen[string(perm)]; dupe {
			continue
		}

		seen[string(perm)] = struct{}{}
		clean = append(clean, string(perm))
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
