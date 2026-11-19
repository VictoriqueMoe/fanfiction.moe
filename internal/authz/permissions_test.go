package authz

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/role"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func declaredPermissionConstants(t *testing.T) map[string]string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "permissions.go", nil, 0)
	require.NoError(t, err)

	declared := make(map[string]string)
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}

		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}

			ident, ok := value.Type.(*ast.Ident)
			if !ok || ident.Name != "Permission" {
				continue
			}

			for i, name := range value.Names {
				lit, ok := value.Values[i].(*ast.BasicLit)
				if !ok {
					continue
				}

				declared[name.Name] = lit.Value
			}
		}
	}

	return declared
}

func TestPermissionCatalogue_ClassifiesEveryDeclaredPermission(t *testing.T) {
	// given
	declared := declaredPermissionConstants(t)
	require.NotEmpty(t, declared)

	classified := make(map[string]struct{}, len(permissionCatalogue))
	for _, def := range permissionCatalogue {
		classified[`"`+string(def.Permission)+`"`] = struct{}{}
	}

	// when
	var unclassified []string
	for name, literal := range declared {
		if name == "PermAll" {
			continue
		}

		if _, ok := classified[literal]; !ok {
			unclassified = append(unclassified, name)
		}
	}

	// then
	assert.Empty(t, unclassified, "every Permission constant must be classified in permissionCatalogue with a staff or restricted scope")
}

func TestPermissionCatalogue_HasNoUnknownEntries(t *testing.T) {
	// given
	declared := declaredPermissionConstants(t)
	literals := make(map[string]struct{}, len(declared))
	for _, literal := range declared {
		literals[literal] = struct{}{}
	}

	// when
	var orphans []Permission
	for _, def := range permissionCatalogue {
		if _, ok := literals[`"`+string(def.Permission)+`"`]; !ok {
			orphans = append(orphans, def.Permission)
		}
	}

	// then
	assert.Empty(t, orphans, "permissionCatalogue must not contain permissions with no declared constant")
}

func TestPermissionCatalogue_ScopeIsAlwaysValid(t *testing.T) {
	for _, def := range permissionCatalogue {
		t.Run(string(def.Permission), func(t *testing.T) {
			// given
			scope := def.Scope

			// when
			valid := scope == ScopeStaff || scope == ScopeRestricted

			// then
			assert.True(t, valid, "scope must be staff or restricted")
			assert.NotEmpty(t, def.Label, "every permission needs a human label")
		})
	}
}

func TestPermissionCatalogue_ExcludesPermAll(t *testing.T) {
	// given
	catalogue := PermissionCatalogue()

	// when
	var found bool
	for _, def := range catalogue {
		if def.Permission == PermAll {
			found = true
		}
	}

	// then
	assert.False(t, found, "PermAll is a code-only wildcard and must never be storable or assignable")
}

func TestIsRoleAssignable(t *testing.T) {
	cases := []struct {
		name string
		perm Permission
		want bool
	}{
		{"ban user is assignable", PermBanUser, true},
		{"wrangle categories is assignable", PermWrangleCategories, true},
		{"manage settings is restricted", PermManageSettings, false},
		{"manage roles is restricted", PermManageRoles, false},
		{"wildcard is never assignable", PermAll, false},
		{"unknown permission is never assignable", Permission("teleport"), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			perm := tc.perm

			// when
			got := IsRoleAssignable(perm)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}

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

func TestEffectivePermissions(t *testing.T) {
	everything := make([]Permission, 0, len(PermissionCatalogue()))
	for _, def := range PermissionCatalogue() {
		everything = append(everything, def.Permission)
	}

	tests := []struct {
		name string
		user model.User
		want []Permission
	}{
		{name: "a member with no role has none", user: model.User{}, want: []Permission{}},
		{name: "an admin has every permission without any rows", user: model.User{Role: string(role.RoleAdmin)}, want: everything},
		{name: "a super admin has every permission without any rows", user: model.User{Role: string(role.RoleSuperAdmin)}, want: everything},
		{name: "a moderator has their role's rows", user: model.User{Role: string(role.RoleModerator), RolePermissions: []string{string(PermBanUser), string(PermViewAdminPanel)}}, want: []Permission{PermViewAdminPanel, PermBanUser}},
		{name: "a role added later has its rows too", user: model.User{Role: "translator", RolePermissions: []string{string(PermWrangleCategories)}}, want: []Permission{PermWrangleCategories}},
		{name: "a restricted permission in the rows is left out", user: model.User{Role: string(role.RoleWrangler), RolePermissions: []string{string(PermManageRoles), string(PermWrangleCategories)}}, want: []Permission{PermWrangleCategories}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got := EffectivePermissions(tc.user)

			// then
			assert.ElementsMatch(t, tc.want, got)
		})
	}
}
