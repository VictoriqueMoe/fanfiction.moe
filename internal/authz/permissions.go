package authz

import (
	"slices"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/role"
)

type (
	Permission string

	PermissionScope string

	PermissionDef struct {
		Permission Permission      `json:"permission"`
		Label      string          `json:"label"`
		Scope      PermissionScope `json:"scope"`
	}
)

const (
	ScopeStaff      PermissionScope = "staff"
	ScopeRestricted PermissionScope = "restricted"
)

const (
	PermAll               Permission = "*"
	PermViewAdminPanel    Permission = "view_admin_panel"
	PermViewAuditLog      Permission = "view_audit_log"
	PermManageSettings    Permission = "manage_settings"
	PermManageRoles       Permission = "manage_roles"
	PermDeleteAnyUser     Permission = "delete_any_user"
	PermBanUser           Permission = "ban_user"
	PermViewUsers         Permission = "view_users"
	PermDeleteAnyComment  Permission = "delete_any_comment"
	PermEditAnyComment    Permission = "edit_any_comment"
	PermEditAnyFanfic     Permission = "edit_any_fanfic"
	PermDeleteAnyFanfic   Permission = "delete_any_fanfic"
	PermWrangleCategories Permission = "wrangle_categories"
	PermManageReports     Permission = "manage_reports"
	PermResetPassword     Permission = "reset_password"
	PermManageUserAccount Permission = "manage_user_account"
	PermManageUserEmail   Permission = "manage_user_email"
	PermSetEmailVerified  Permission = "set_email_verified"
)

var (
	permissionCatalogue = []PermissionDef{
		{PermViewAdminPanel, "View admin panel", ScopeStaff},
		{PermViewAuditLog, "View audit log", ScopeStaff},
		{PermManageSettings, "Manage site settings", ScopeRestricted},
		{PermManageRoles, "Manage roles and permissions", ScopeRestricted},
		{PermDeleteAnyUser, "Delete any user", ScopeStaff},
		{PermBanUser, "Ban and lock users", ScopeStaff},
		{PermViewUsers, "View user records", ScopeStaff},
		{PermDeleteAnyComment, "Delete any comment", ScopeStaff},
		{PermEditAnyComment, "Edit any comment", ScopeStaff},
		{PermEditAnyFanfic, "Edit any story", ScopeStaff},
		{PermDeleteAnyFanfic, "Delete any story", ScopeStaff},
		{PermWrangleCategories, "Review, rename and merge fandoms, characters and tags", ScopeStaff},
		{PermManageReports, "Handle reports", ScopeStaff},
		{PermResetPassword, "Reset user passwords", ScopeStaff},
		{PermManageUserAccount, "Manage user accounts", ScopeStaff},
		{PermManageUserEmail, "Manage user email addresses", ScopeStaff},
		{PermSetEmailVerified, "Set email verified", ScopeStaff},
	}

	permissionIndex = buildPermissionIndex()

	defaultModeratorPermissions = []Permission{
		PermViewAdminPanel,
		PermViewUsers,
		PermDeleteAnyComment,
		PermEditAnyComment,
		PermBanUser,
		PermManageUserAccount,
		PermEditAnyFanfic,
		PermDeleteAnyFanfic,
		PermManageReports,
	}

	defaultWranglerPermissions = []Permission{
		PermViewAdminPanel,
		PermWrangleCategories,
	}
)

func buildPermissionIndex() map[Permission]PermissionDef {
	index := make(map[Permission]PermissionDef, len(permissionCatalogue))
	for _, def := range permissionCatalogue {
		index[def.Permission] = def
	}

	return index
}

func PermissionCatalogue() []PermissionDef {
	return slices.Clone(permissionCatalogue)
}

func LookupPermission(perm Permission) (PermissionDef, bool) {
	def, ok := permissionIndex[perm]

	return def, ok
}

func IsKnownPermission(perm Permission) bool {
	_, ok := permissionIndex[perm]

	return ok
}

func IsRoleAssignable(perm Permission) bool {
	def, ok := permissionIndex[perm]

	return ok && def.Scope != ScopeRestricted
}

func RoleAssignablePermissions() []PermissionDef {
	result := make([]PermissionDef, 0, len(permissionCatalogue))
	for _, def := range permissionCatalogue {
		if def.Scope == ScopeRestricted {
			continue
		}

		result = append(result, def)
	}

	return result
}

func EffectivePermissions(user model.User) []Permission {
	if IsImmutableRole(role.Role(user.Role)) {
		granted := make([]Permission, 0, len(permissionCatalogue))
		for _, def := range permissionCatalogue {
			granted = append(granted, def.Permission)
		}

		return granted
	}

	granted := make([]Permission, 0, len(user.RolePermissions))
	for _, def := range permissionCatalogue {
		if def.Scope != ScopeRestricted && slices.Contains(user.RolePermissions, string(def.Permission)) {
			granted = append(granted, def.Permission)
		}
	}

	return granted
}

func IsImmutableRole(r role.Role) bool {
	return r == role.RoleAdmin || r == role.RoleSuperAdmin
}

func ImmutableRoles() []role.Role {
	return []role.Role{role.RoleSuperAdmin, role.RoleAdmin}
}

func IsEditableSystemRole(r role.Role) bool {
	return r == role.RoleModerator || r == role.RoleWrangler
}

func EditableSystemRoles() []role.Role {
	return []role.Role{role.RoleModerator, role.RoleWrangler}
}

func DefaultRolePermissions(r role.Role) []Permission {
	switch r {
	case role.RoleModerator:
		return slices.Clone(defaultModeratorPermissions)
	case role.RoleWrangler:
		return slices.Clone(defaultWranglerPermissions)
	default:
		return nil
	}
}
