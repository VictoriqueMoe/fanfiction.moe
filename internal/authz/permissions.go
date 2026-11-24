package authz

import (
	"slices"

	"fanfiction.moe/internal/role"
)

type (
	Permission string
)

const (
	PermViewAdminPanel     Permission = "view_admin_panel"
	PermViewAuditLog       Permission = "view_audit_log"
	PermManageSettings     Permission = "manage_settings"
	PermManageRoles        Permission = "manage_roles"
	PermDeleteAnyUser      Permission = "delete_any_user"
	PermBanUser            Permission = "ban_user"
	PermViewUsers          Permission = "view_users"
	PermDeleteAnyComment   Permission = "delete_any_comment"
	PermEditAnyComment     Permission = "edit_any_comment"
	PermEditAnyFanfic      Permission = "edit_any_fanfic"
	PermDeleteAnyFanfic    Permission = "delete_any_fanfic"
	PermWrangleCategories  Permission = "wrangle_categories"
	PermManageReports      Permission = "manage_reports"
	PermResetPassword      Permission = "reset_password"
	PermManageUserAccount  Permission = "manage_user_account"
	PermManageUserEmail    Permission = "manage_user_email"
	PermSetEmailVerified   Permission = "set_email_verified"
	PermEditAnyCharacter   Permission = "edit_any_character"
	PermDeleteAnyCharacter Permission = "delete_any_character"
)

var (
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
