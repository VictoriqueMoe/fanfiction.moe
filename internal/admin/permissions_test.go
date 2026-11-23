package admin

import (
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func expectPermissionTable(m *testMocks) {
	m.permRepo.EXPECT().ListPermissions(mock.Anything).Return([]model.Permission{
		{Name: string(authz.PermViewAdminPanel), Label: "View admin panel"},
		{Name: string(authz.PermManageSettings), Label: "Manage site settings", Restricted: true},
		{Name: string(authz.PermViewUsers), Label: "View user records"},
		{Name: string(authz.PermEditAnyFanfic), Label: "Edit any story"},
		{Name: string(authz.PermWrangleCategories), Label: "Review, rename and merge fandoms, characters and tags"},
	}, nil)
}

func TestUpdateRolePermissions_AFailedPermissionListChangesNothing(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.permRepo.EXPECT().ListPermissions(mock.Anything).Return(nil, errors.New("boom"))

	// when
	err := svc.UpdateRolePermissions(context.Background(), uuid.New(), string(role.RoleModerator), []string{string(authz.PermViewUsers)})

	// then the strict repository mock sees no write
	require.Error(t, err)
}

func TestUpdateRolePermissions_RejectsImmutableRoles(t *testing.T) {
	tests := []struct {
		name string
		role role.Role
	}{
		{name: "super admin", role: role.RoleSuperAdmin},
		{name: "admin", role: role.RoleAdmin},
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
		{name: "the wildcard", perm: "*"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			expectPermissionTable(m)

			// when
			err := svc.UpdateRolePermissions(context.Background(), uuid.New(), string(role.RoleModerator), []string{tt.perm})

			// then
			assert.ErrorIs(t, err, ErrUnknownPermission)
		})
	}
}

func TestUpdateRolePermissions_RejectsRestrictedPermissions(t *testing.T) {
	// given
	svc, m := newTestService(t)
	expectPermissionTable(m)

	// when
	err := svc.UpdateRolePermissions(context.Background(), uuid.New(), string(role.RoleModerator), []string{string(authz.PermManageSettings)})

	// then
	assert.ErrorIs(t, err, ErrRestrictedPermission)
}

func TestUpdateRolePermissions_SortsDeduplicatesAndAudits(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	expectPermissionTable(m)
	m.permRepo.EXPECT().SetRolePermissions(mock.Anything, spec.RolePermissionsUpdate{
		RoleName:    string(role.RoleWrangler),
		Permissions: []string{string(authz.PermEditAnyFanfic), string(authz.PermWrangleCategories)},
	}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    actor,
		Action:     audit.ActionUpdateRolePermissions,
		TargetType: audit.TargetRole,
		TargetID:   string(role.RoleWrangler),
		Details:    "edit_any_fanfic,wrangle_categories",
	}).Return(nil)

	// when
	err := svc.UpdateRolePermissions(context.Background(), actor, string(role.RoleWrangler), []string{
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
	expectPermissionTable(m)
	m.permRepo.EXPECT().SetRolePermissions(mock.Anything, spec.RolePermissionsUpdate{RoleName: string(role.RoleModerator), Permissions: []string{}}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	// when
	err := svc.UpdateRolePermissions(context.Background(), actor, string(role.RoleModerator), nil)

	// then
	require.NoError(t, err)
}

func TestGetPermissionSettings_ListsTheEditableRolesWithTheirPermissions(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.permRepo.EXPECT().ListAssignablePermissions(mock.Anything).Return([]model.Permission{
		{Name: string(authz.PermViewAdminPanel), Label: "View admin panel"},
		{Name: string(authz.PermBanUser), Label: "Ban and lock users"},
	}, nil)
	m.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(map[string][]string{
		string(role.RoleModerator): {string(authz.PermViewUsers), string(authz.PermBanUser)},
	}, nil)

	// when
	got, err := svc.GetPermissionSettings(context.Background())

	// then the offered permissions come from the table, the immutable roles never appear, and a role with nothing granted answers an empty list
	require.NoError(t, err)
	assert.Equal(t, []dto.PermissionCatalogueItem{
		{Permission: string(authz.PermViewAdminPanel), Label: "View admin panel"},
		{Permission: string(authz.PermBanUser), Label: "Ban and lock users"},
	}, got.Permissions)
	require.Len(t, got.Roles, 2)
	assert.Equal(t, "moderator", got.Roles[0].Role)
	assert.Equal(t, "Moderator", got.Roles[0].Label)
	assert.Equal(t, []string{string(authz.PermBanUser), string(authz.PermViewUsers)}, got.Roles[0].Permissions)
	assert.Equal(t, "wrangler", got.Roles[1].Role)
	assert.Equal(t, []string{}, got.Roles[1].Permissions)
}

func TestGetPermissionSettings_AFailedPermissionListIsAnError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.permRepo.EXPECT().ListAssignablePermissions(mock.Anything).Return(nil, errors.New("boom"))

	// when
	_, err := svc.GetPermissionSettings(context.Background())

	// then
	require.Error(t, err)
}

func TestGetPermissionSettings_RepoErrors(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.permRepo.EXPECT().ListAssignablePermissions(mock.Anything).Return(nil, nil)
	m.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(nil, errors.New("boom"))

	// when
	_, err := svc.GetPermissionSettings(context.Background())

	// then
	require.Error(t, err)
}
