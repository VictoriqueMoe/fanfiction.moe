package authz

import (
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type testDeps struct {
	roleRepo *repository.MockRoleRepository
	permRepo *repository.MockPermissionRepository
}

func newTestService(t *testing.T) (*service, *testDeps) {
	deps := &testDeps{
		roleRepo: repository.NewMockRoleRepository(t),
		permRepo: repository.NewMockPermissionRepository(t),
	}
	svc := NewService(deps.roleRepo, deps.permRepo).(*service)

	return svc, deps
}

func seededTable() map[string][]string {
	table := make(map[string][]string)
	for _, r := range EditableSystemRoles() {
		perms := DefaultRolePermissions(r)
		stored := make([]string, len(perms))
		for i, p := range perms {
			stored[i] = string(p)
		}

		table[string(r)] = stored
	}

	return table
}

func TestUsersWithPermission_FindsTheImmutableRolesAndEveryRoleGrantedIt(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	moderator := uuid.New()
	deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(seededTable(), nil)
	deps.roleRepo.EXPECT().GetUsersByRoles(mock.Anything, []role.Role{role.RoleSuperAdmin, role.RoleAdmin, role.RoleModerator}).Return([]uuid.UUID{moderator}, nil)

	// when
	got, err := svc.UsersWithPermission(context.Background(), PermManageReports)

	// then
	assert.NoError(t, err)
	assert.Equal(t, []uuid.UUID{moderator}, got)
}

func TestUsersWithPermission_ARestrictedPermissionStaysWithTheImmutableRoles(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	admin := uuid.New()
	deps.roleRepo.EXPECT().GetUsersByRoles(mock.Anything, []role.Role{role.RoleSuperAdmin, role.RoleAdmin}).Return([]uuid.UUID{admin}, nil)

	// when
	got, err := svc.UsersWithPermission(context.Background(), PermManageSettings)

	// then
	assert.NoError(t, err)
	assert.Equal(t, []uuid.UUID{admin}, got)
}

func TestUsersWithPermission_PassesAFailureOn(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(nil, errors.New("db down"))

	// when
	_, err := svc.UsersWithPermission(context.Background(), PermManageReports)

	// then
	assert.Error(t, err)
}

func TestCan_NilUserIDDenied(t *testing.T) {
	// given
	svc, _ := newTestService(t)

	// when
	got := svc.Can(context.Background(), uuid.Nil, PermViewAdminPanel)

	// then
	assert.False(t, got)
}

func TestCan_RoleRepoErrorDenied(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return("", errors.New("db down"))

	// when
	got := svc.Can(context.Background(), userID, PermViewAdminPanel)

	// then
	assert.False(t, got)
}

func TestCan_PermissionRepoErrorDeniesClosed(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleModerator, nil)
	deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(nil, errors.New("db down"))

	// when
	got := svc.Can(context.Background(), userID, PermViewAdminPanel)

	// then
	assert.False(t, got)
}

func TestCan_NoRoleDeniedWithoutReadingTables(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return("", nil)

	// when
	got := svc.Can(context.Background(), userID, PermViewAdminPanel)

	// then
	assert.False(t, got)
	deps.permRepo.AssertNotCalled(t, "GetRolePermissions", mock.Anything)
}

func TestCan_UnknownRoleDenied(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return("gardener", nil)

	// when
	got := svc.Can(context.Background(), userID, PermViewAdminPanel)

	// then
	assert.False(t, got)
}

func TestCan_SuperAdminGrantsEverythingWithoutReadingTables(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleSuperAdmin, nil)

	// when
	got := svc.Can(context.Background(), userID, PermManageSettings)

	// then
	assert.True(t, got)
	deps.permRepo.AssertNotCalled(t, "GetRolePermissions", mock.Anything)
}

func TestCan_AdminGrantsEverythingWithoutReadingTables(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleAdmin, nil)

	// when
	got := svc.Can(context.Background(), userID, PermDeleteAnyUser)

	// then
	assert.True(t, got)
	deps.permRepo.AssertNotCalled(t, "GetRolePermissions", mock.Anything)
}

func TestCan_ModeratorUsesStoredTable(t *testing.T) {
	cases := []struct {
		name string
		perm Permission
		want bool
	}{
		{"view admin panel allowed", PermViewAdminPanel, true},
		{"view users allowed", PermViewUsers, true},
		{"delete any comment allowed", PermDeleteAnyComment, true},
		{"edit any comment allowed", PermEditAnyComment, true},
		{"ban user allowed", PermBanUser, true},
		{"manage user account allowed", PermManageUserAccount, true},
		{"edit any story allowed", PermEditAnyFanfic, true},
		{"delete any story allowed", PermDeleteAnyFanfic, true},
		{"manage reports allowed", PermManageReports, true},
		{"wrangle categories denied", PermWrangleCategories, false},
		{"manage user email denied", PermManageUserEmail, false},
		{"set email verified denied", PermSetEmailVerified, false},
		{"reset password denied", PermResetPassword, false},
		{"delete any user denied", PermDeleteAnyUser, false},
		{"view audit log denied", PermViewAuditLog, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, deps := newTestService(t)
			userID := uuid.New()
			deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleModerator, nil)
			deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(seededTable(), nil)

			// when
			got := svc.Can(context.Background(), userID, tc.perm)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCan_WranglerUsesStoredTable(t *testing.T) {
	cases := []struct {
		name string
		perm Permission
		want bool
	}{
		{"view admin panel allowed", PermViewAdminPanel, true},
		{"wrangle categories allowed", PermWrangleCategories, true},
		{"ban user denied", PermBanUser, false},
		{"edit any story denied", PermEditAnyFanfic, false},
		{"delete any comment denied", PermDeleteAnyComment, false},
		{"manage reports denied", PermManageReports, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, deps := newTestService(t)
			userID := uuid.New()
			deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleWrangler, nil)
			deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(seededTable(), nil)

			// when
			got := svc.Can(context.Background(), userID, tc.perm)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCan_RestrictedPermissionsNeverConsultTheStoredTable(t *testing.T) {
	cases := []struct {
		name string
		perm Permission
	}{
		{"manage settings", PermManageSettings},
		{"manage roles", PermManageRoles},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, deps := newTestService(t)
			userID := uuid.New()
			deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleModerator, nil)

			// when
			got := svc.Can(context.Background(), userID, tc.perm)

			// then
			assert.False(t, got, "a restricted permission must never resolve for a non-immutable role")
			deps.permRepo.AssertNotCalled(t, "GetRolePermissions", mock.Anything)
		})
	}
}

func TestCan_UntickedModeratorPermissionIsRevoked(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleModerator, nil)
	deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).
		Return(map[string][]string{string(role.RoleModerator): {string(PermViewAdminPanel)}}, nil)

	// when
	got := svc.Can(context.Background(), userID, PermBanUser)

	// then
	assert.False(t, got)
}

func TestCan_SmuggledRestrictedPermissionInTheStoredTableIsIgnored(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleModerator, nil)

	// when
	got := svc.Can(context.Background(), userID, PermManageRoles)

	// then
	assert.False(t, got)
	deps.permRepo.AssertNotCalled(t, "GetRolePermissions", mock.Anything)
}

func TestEffectivePermissions(t *testing.T) {
	t.Run("nil user has none", func(t *testing.T) {
		// given
		svc, _ := newTestService(t)

		// when
		got := svc.EffectivePermissions(context.Background(), uuid.Nil)

		// then
		assert.Nil(t, got)
	})

	t.Run("admin gets the whole catalogue", func(t *testing.T) {
		// given
		svc, deps := newTestService(t)
		userID := uuid.New()
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleAdmin, nil)

		// when
		got := svc.EffectivePermissions(context.Background(), userID)

		// then
		assert.Len(t, got, len(PermissionCatalogue()))
		assert.NotContains(t, got, PermAll)
	})

	t.Run("roleless user gets none without reading tables", func(t *testing.T) {
		// given
		svc, deps := newTestService(t)
		userID := uuid.New()
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return("", nil)

		// when
		got := svc.EffectivePermissions(context.Background(), userID)

		// then
		assert.Nil(t, got)
		deps.permRepo.AssertNotCalled(t, "GetRolePermissions", mock.Anything)
	})

	t.Run("moderator gets the stored table", func(t *testing.T) {
		// given
		svc, deps := newTestService(t)
		userID := uuid.New()
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleModerator, nil)
		deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).
			Return(map[string][]string{string(role.RoleModerator): {string(PermViewAdminPanel), string(PermBanUser)}}, nil)

		// when
		got := svc.EffectivePermissions(context.Background(), userID)

		// then
		assert.ElementsMatch(t, []Permission{PermViewAdminPanel, PermBanUser}, got)
	})

	t.Run("a restricted permission smuggled into the stored table is filtered out", func(t *testing.T) {
		// given
		svc, deps := newTestService(t)
		userID := uuid.New()
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleWrangler, nil)
		deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).
			Return(map[string][]string{string(role.RoleWrangler): {string(PermManageRoles), string(PermWrangleCategories)}}, nil)

		// when
		got := svc.EffectivePermissions(context.Background(), userID)

		// then
		assert.Equal(t, []Permission{PermWrangleCategories}, got)
	})

	t.Run("a table load failure grants nothing", func(t *testing.T) {
		// given
		svc, deps := newTestService(t)
		userID := uuid.New()
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(role.RoleModerator, nil)
		deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(nil, errors.New("db down"))

		// when
		got := svc.EffectivePermissions(context.Background(), userID)

		// then
		assert.Nil(t, got)
	})
}
