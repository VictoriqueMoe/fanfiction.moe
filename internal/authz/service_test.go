package authz

import (
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type testDeps struct {
	roleRepo *repository.MockRoleRepository
	userRepo *repository.MockUserRepository
	permRepo *repository.MockPermissionRepository
}

func newTestService(t *testing.T) (*service, *testDeps) {
	deps := &testDeps{
		roleRepo: repository.NewMockRoleRepository(t),
		userRepo: repository.NewMockUserRepository(t),
		permRepo: repository.NewMockPermissionRepository(t),
	}
	svc := NewService(deps.roleRepo, deps.userRepo, deps.permRepo).(*service)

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

func TestIsBanned_True(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.userRepo.EXPECT().IsBanned(mock.Anything, userID).Return(true, nil)

	// when
	got := svc.IsBanned(context.Background(), userID)

	// then
	assert.True(t, got)
}

func TestIsBanned_False(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.userRepo.EXPECT().IsBanned(mock.Anything, userID).Return(false, nil)

	// when
	got := svc.IsBanned(context.Background(), userID)

	// then
	assert.False(t, got)
}

func TestIsBanned_RepoErrorTreatsTheAccountAsBanned(t *testing.T) {
	// given a ban lookup that cannot be answered
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.userRepo.EXPECT().IsBanned(mock.Anything, userID).Return(false, errors.New("db down"))

	// when
	got := svc.IsBanned(context.Background(), userID)

	// then a database failure must never hand access to a banned account
	assert.True(t, got)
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
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleModerator, nil)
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
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleSuperAdmin, nil)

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
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleAdmin, nil)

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
			deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleModerator, nil)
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
			deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleWrangler, nil)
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
			deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleModerator, nil)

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
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleModerator, nil)
	deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).
		Return(map[string][]string{string(RoleModerator): {string(PermViewAdminPanel)}}, nil)

	// when
	got := svc.Can(context.Background(), userID, PermBanUser)

	// then
	assert.False(t, got)
}

func TestCan_SmuggledRestrictedPermissionInTheStoredTableIsIgnored(t *testing.T) {
	// given
	svc, deps := newTestService(t)
	userID := uuid.New()
	deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleModerator, nil)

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
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleAdmin, nil)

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
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleModerator, nil)
		deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).
			Return(map[string][]string{string(RoleModerator): {string(PermViewAdminPanel), string(PermBanUser)}}, nil)

		// when
		got := svc.EffectivePermissions(context.Background(), userID)

		// then
		assert.ElementsMatch(t, []Permission{PermViewAdminPanel, PermBanUser}, got)
	})

	t.Run("a restricted permission smuggled into the stored table is filtered out", func(t *testing.T) {
		// given
		svc, deps := newTestService(t)
		userID := uuid.New()
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleWrangler, nil)
		deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).
			Return(map[string][]string{string(RoleWrangler): {string(PermManageRoles), string(PermWrangleCategories)}}, nil)

		// when
		got := svc.EffectivePermissions(context.Background(), userID)

		// then
		assert.Equal(t, []Permission{PermWrangleCategories}, got)
	})

	t.Run("a table load failure grants nothing", func(t *testing.T) {
		// given
		svc, deps := newTestService(t)
		userID := uuid.New()
		deps.roleRepo.EXPECT().GetRole(mock.Anything, userID).Return(RoleModerator, nil)
		deps.permRepo.EXPECT().GetRolePermissions(mock.Anything).Return(nil, errors.New("db down"))

		// when
		got := svc.EffectivePermissions(context.Background(), userID)

		// then
		assert.Nil(t, got)
	})
}
