package authz

import (
	"testing"

	"fanfiction.moe/internal/role"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImmutableAndEditableRoles(t *testing.T) {
	cases := []struct {
		name          string
		role          role.Role
		wantImmutable bool
		wantEditable  bool
	}{
		{"super admin is immutable", role.RoleSuperAdmin, true, false},
		{"admin is immutable", role.RoleAdmin, true, false},
		{"moderator is editable", role.RoleModerator, false, true},
		{"wrangler is editable", role.RoleWrangler, false, true},
		{"no role is neither", "", false, false},
		{"unknown role is neither", "gardener", false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			r := tc.role

			// when
			immutable := IsImmutableRole(r)
			editable := IsEditableSystemRole(r)

			// then
			assert.Equal(t, tc.wantImmutable, immutable)
			assert.Equal(t, tc.wantEditable, editable)
		})
	}
}

func TestEditableSystemRoles_ExcludesImmutableRoles(t *testing.T) {
	// given
	editable := EditableSystemRoles()

	// when
	require.Len(t, editable, 2)

	// then
	for _, r := range editable {
		assert.False(t, IsImmutableRole(r), "an immutable role must never be exposed as editable")
	}
}

func TestDefaultRolePermissions_MatchesSeededSets(t *testing.T) {
	// given
	wantModerator := []Permission{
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
	wantWrangler := []Permission{
		PermViewAdminPanel,
		PermWrangleCategories,
	}

	// when
	gotModerator := DefaultRolePermissions(role.RoleModerator)
	gotWrangler := DefaultRolePermissions(role.RoleWrangler)

	// then
	assert.Equal(t, wantModerator, gotModerator)
	assert.Equal(t, wantWrangler, gotWrangler)
	assert.Nil(t, DefaultRolePermissions(role.RoleAdmin))
	assert.Nil(t, DefaultRolePermissions(role.RoleSuperAdmin))
}
