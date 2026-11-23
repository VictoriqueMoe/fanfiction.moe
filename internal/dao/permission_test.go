package dao_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model/spec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func declaredPermissionConstants(t *testing.T) map[string]string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "../authz/permissions.go", nil, 0)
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

				literal, err := strconv.Unquote(lit.Value)
				require.NoError(t, err)

				declared[literal] = name.Name
			}
		}
	}

	return declared
}

func TestPermissionDAO_ListPermissions_HoldsExactlyTheDeclaredPermissions(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	declared := declaredPermissionConstants(t)
	require.NotEmpty(t, declared)

	// when
	got, err := repos.Permission.ListPermissions(context.Background())

	// then every constant the code checks has a row, and every row has a constant and a label
	require.NoError(t, err)
	stored := make(map[string]struct{}, len(got))
	for _, def := range got {
		stored[def.Name] = struct{}{}
		assert.Contains(t, declared, def.Name, "the permissions table holds %s, which no constant declares", def.Name)
		assert.NotEmpty(t, def.Label, "%s needs a label for the admin pages", def.Name)
	}

	for literal, name := range declared {
		assert.Contains(t, stored, literal, "%s has no row in the permissions table", name)
	}
}

func TestPermissionDAO_ListAssignablePermissions_LeavesOutTheAdminsOnlyOnes(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)

	// when
	every, everyErr := repos.Permission.ListPermissions(context.Background())
	assignable, assignableErr := repos.Permission.ListAssignablePermissions(context.Background())

	// then site settings and roles stay with admins, and the rest keep the order the admin page shows
	require.NoError(t, everyErr)
	require.NoError(t, assignableErr)
	var restricted, offered []string
	for _, def := range every {
		if def.Restricted {
			restricted = append(restricted, def.Name)
			continue
		}

		offered = append(offered, def.Name)
	}

	names := make([]string, len(assignable))
	for i, def := range assignable {
		names[i] = def.Name
	}

	assert.ElementsMatch(t, []string{"manage_settings", "manage_roles"}, restricted)
	assert.Equal(t, offered, names)
	assert.Equal(t, "view_admin_panel", names[0])
}

func TestPermissionDAO_SetRolePermissions_RefusesAPermissionWithNoRow(t *testing.T) {
	for _, unknown := range []string{"launch_rockets", "*"} {
		t.Run(unknown, func(t *testing.T) {
			// given
			repos := daotest.NewRepos(t)

			// when
			err := repos.Permission.SetRolePermissions(context.Background(), spec.RolePermissionsUpdate{RoleName: "moderator", Permissions: []string{unknown}})

			// then
			require.Error(t, err)
		})
	}
}

func TestPermissionDAO_GetRolePermissions_LeavesOutAdminsOnlyRows(t *testing.T) {
	// given a restricted permission planted straight into a role's rows
	repos := daotest.NewRepos(t)
	_, err := repos.DB().ExecContext(context.Background(), `INSERT INTO role_permissions (role, permission) VALUES ('moderator', 'manage_roles')`)
	require.NoError(t, err)

	// when
	got, err := repos.Permission.GetRolePermissions(context.Background())

	// then it never counts as granted
	require.NoError(t, err)
	assert.NotContains(t, got["moderator"], "manage_roles")
	assert.Contains(t, got["moderator"], "view_admin_panel")
}
