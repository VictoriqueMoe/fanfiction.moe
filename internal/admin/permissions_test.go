package admin

import (
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUpdateRolePermissions_RejectsImmutableRoles(t *testing.T) {
	tests := []struct {
		name string
		role role.Role
	}{
		{name: "super admin", role: authz.RoleSuperAdmin},
		{name: "admin", role: authz.RoleAdmin},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, _ := newTestService(t)

			// when
			err := svc.UpdateRolePermissions(context.Background(), uuid.New(), string(tt.role), []string{string(authz.PermViewUsers)})

			// then
			assert.ErrorIs(t, err, ErrImmutableRole)
		})
	}
}

func TestUpdateRolePermissions_RejectsUnknownRole(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	err := svc.UpdateRolePermissions(context.Background(), uuid.New(), "owner", nil)

	// then
	assert.ErrorIs(t, err, ErrUnknownRole)
}

func TestUpdateRolePermissions_RejectsUnknownPermission(t *testing.T) {
	tests := []struct {
		name string
		perm string
	}{
		{name: "an invented permission", perm: "launch_rockets"},
		{name: "the wildcard", perm: string(authz.PermAll)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, _ := newTestService(t)

			// when
			err := svc.UpdateRolePermissions(context.Background(), uuid.New(), string(authz.RoleModerator), []string{tt.perm})

			// then
			assert.ErrorIs(t, err, ErrUnknownPermission)
		})
	}
}

func TestUpdateRolePermissions_RejectsRestrictedPermissions(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	err := svc.UpdateRolePermissions(context.Background(), uuid.New(), string(authz.RoleModerator), []string{string(authz.PermManageSettings)})

	// then
	assert.ErrorIs(t, err, ErrRestrictedPermission)
}

func TestUpdateRolePermissions_SortsDeduplicatesAndAudits(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	m.permRepo.EXPECT().SetRolePermissions(mock.Anything, spec.RolePermissionsUpdate{
		RoleName:    string(authz.RoleWrangler),
		Permissions: []string{string(authz.PermEditAnyFanfic), string(authz.PermWrangleCategories)},
	}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    actor,
		Action:     audit.ActionUpdateRolePermissions,
		TargetType: audit.TargetRole,
		TargetID:   string(authz.RoleWrangler),
		Details:    "edit_any_fanfic,wrangle_categories",
	}).Return(nil)

	// when
	err := svc.UpdateRolePermissions(context.Background(), actor, string(authz.RoleWrangler), []string{
		string(authz.PermWrangleCategories),
		" " + string(authz.PermEditAnyFanfic) + " ",
		string(authz.PermWrangleCategories),
	})

	// then
	require.NoError(t, err)
}

func TestUpdateRolePermissions_UnticksEverything(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	m.permRepo.EXPECT().SetRolePermissions(mock.Anything, spec.RolePermissionsUpdate{RoleName: string(authz.RoleModerator), Permissions: []string{}}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	// when
	err := svc.UpdateRolePermissions(context.Background(), actor, string(authz.RoleModerator), nil)

	// then
	require.NoError(t, err)
}

func TestGetPermissionSettings_ListsTheEditableRolesWithTheirPermissions(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(map[string][]string{
		string(authz.RoleModerator): {string(authz.PermViewUsers), string(authz.PermBanUser)},
	}, nil)

	// when
	got, err := svc.GetPermissionSettings(context.Background())

	// then the immutable roles never appear, and a role with nothing granted answers an empty list
	require.NoError(t, err)
	require.Len(t, got.Roles, 2)
	assert.Equal(t, "moderator", got.Roles[0].Role)
	assert.Equal(t, "Moderator", got.Roles[0].Label)
	assert.Equal(t, []string{string(authz.PermBanUser), string(authz.PermViewUsers)}, got.Roles[0].Permissions)
	assert.Equal(t, "wrangler", got.Roles[1].Role)
	assert.Equal(t, []string{}, got.Roles[1].Permissions)
	for _, item := range got.Permissions {
		assert.True(t, authz.IsRoleAssignable(authz.Permission(item.Permission)), "%s is offered but cannot be assigned", item.Permission)
	}
}

func TestGetPermissionSettings_RepoErrors(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(nil, errors.New("boom"))

	// when
	_, err := svc.GetPermissionSettings(context.Background())

	// then
	require.Error(t, err)
}
