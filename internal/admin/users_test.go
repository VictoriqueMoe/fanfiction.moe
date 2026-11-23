package admin

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/password"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func expectRoles(m *testMocks, actor uuid.UUID, actorRole role.Role, target uuid.UUID, targetRole role.Role) {
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(actorRole, nil)
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(&model.User{ID: target, Role: string(targetRole)}, nil)
}

func TestListUsers_WithoutASearchListsEveryone(t *testing.T) {
	// given
	svc, m := newTestService(t)
	uid := uuid.New()
	m.userRepo.EXPECT().ListAll(mock.Anything, spec.UserListFilter{Limit: 10, Offset: 0}).Return([]model.User{
		{ID: uid, Username: "a", DisplayName: "A", Role: string(role.RoleAdmin), BannedAt: new("2026-01-01")},
		{ID: uuid.New(), Username: "b", DisplayName: "B", LockedAt: new("2026-01-02")},
	}, 2, nil)

	// when
	got, err := svc.ListUsers(context.Background(), "", bounds.NewPage(10, 0))

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, got.Total)
	assert.Len(t, got.Users, 2)
	assert.True(t, got.Users[0].Banned)
	assert.Equal(t, role.RoleAdmin, got.Users[0].Role)
	assert.False(t, got.Users[1].Banned)
	assert.True(t, got.Users[1].Locked)
}

func TestListUsers_ASearchGoesThroughTheSearchSystemIncludingBannedMembers(t *testing.T) {
	// given search ranked bob above alice
	svc, m := newTestService(t)
	alice := uuid.New()
	bob := uuid.New()
	lookup := spec.SearchQuery{
		IncludeHidden: true,
		Query:         "query",
		Types:         []model.SearchEntityType{model.SearchEntityUser},
		Limit:         10,
	}
	m.searchRepo.EXPECT().Search(mock.Anything, lookup).Return([]model.SearchResult{{ID: bob.String()}, {ID: alice.String()}}, nil)
	m.searchRepo.EXPECT().Count(mock.Anything, lookup).Return(2, nil)
	m.userRepo.EXPECT().GetByIDs(mock.Anything, []uuid.UUID{bob, alice}).Return([]model.User{
		{ID: alice, Username: "alice"},
		{ID: bob, Username: "bob", BannedAt: new("2026-01-01")},
	}, nil)

	// when
	got, err := svc.ListUsers(context.Background(), "  query ", bounds.NewPage(10, 0))

	// then the search order is kept
	require.NoError(t, err)
	assert.Equal(t, 2, got.Total)
	require.Len(t, got.Users, 2)
	assert.Equal(t, "bob", got.Users[0].Username)
	assert.True(t, got.Users[0].Banned)
	assert.Equal(t, "alice", got.Users[1].Username)
}

func TestListUsers_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	m.userRepo.EXPECT().ListAll(mock.Anything, spec.UserListFilter{Limit: 10, Offset: 0}).Return(nil, 0, errors.New("boom"))

	// when
	_, err := svc.ListUsers(context.Background(), "", bounds.NewPage(10, 0))

	// then
	require.Error(t, err)
}

func TestGetUser_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	uid := uuid.New()
	bannerID := uuid.New()
	m.userRepo.EXPECT().GetAdminDetail(mock.Anything, uid).Return(&model.UserAdminDetail{
		User: model.User{
			ID:                uid,
			Username:          "a",
			Email:             "a@example.com",
			EmailVerified:     true,
			DisplayNameLocked: true,
			BannedAt:          new("2026-01-01"),
			BannedBy:          &bannerID,
			BanReason:         "spam",
			LockedAt:          new("2026-01-02"),
			LockReason:        "cooling off",
		},
		BannedByUser: &model.User{ID: bannerID, Username: "mod"},
	}, nil)

	// when
	got, err := svc.GetUser(context.Background(), uid)

	// then
	require.NoError(t, err)
	assert.Equal(t, uid, got.ID)
	assert.Equal(t, "a@example.com", got.Email)
	assert.True(t, got.EmailVerified)
	assert.True(t, got.DisplayNameLocked)
	assert.True(t, got.Banned)
	assert.Equal(t, "spam", got.BanReason)
	assert.Equal(t, "2026-01-01", got.BannedAt)
	require.NotNil(t, got.BannedBy)
	assert.Equal(t, "mod", got.BannedBy.Username)
	assert.True(t, got.Locked)
	assert.Equal(t, "cooling off", got.LockReason)
}

func TestGetUser_NotFound(t *testing.T) {
	// given
	svc, m := newTestService(t)
	uid := uuid.New()
	m.userRepo.EXPECT().GetAdminDetail(mock.Anything, uid).Return(nil, nil)

	// when
	_, err := svc.GetUser(context.Background(), uid)

	// then
	assert.ErrorIs(t, err, ErrUserNotFound)
}

func TestGetUser_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	uid := uuid.New()
	m.userRepo.EXPECT().GetAdminDetail(mock.Anything, uid).Return(nil, errors.New("boom"))

	// when
	_, err := svc.GetUser(context.Background(), uid)

	// then
	require.Error(t, err)
}

func TestSetUserRole_ProtectedSuperAdmin(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleSuperAdmin, nil)
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(&model.User{ID: target, Role: string(role.RoleSuperAdmin)}, nil)

	// when
	err := svc.SetUserRole(context.Background(), actor, target, role.RoleModerator)

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestSetUserRole_CannotGrantAtOrAboveOwnRank(t *testing.T) {
	// given
	tests := []struct {
		name      string
		actorRole role.Role
		granted   role.Role
	}{
		{name: "admin cannot mint a super_admin", actorRole: role.RoleAdmin, granted: role.RoleSuperAdmin},
		{name: "admin cannot mint another admin", actorRole: role.RoleAdmin, granted: role.RoleAdmin},
		{name: "moderator cannot mint another moderator", actorRole: role.RoleModerator, granted: role.RoleModerator},
		{name: "moderator cannot mint a wrangler", actorRole: role.RoleModerator, granted: role.RoleWrangler},
		{name: "super_admin cannot mint another super_admin", actorRole: role.RoleSuperAdmin, granted: role.RoleSuperAdmin},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, m := newTestService(t)
			actor := uuid.New()
			target := uuid.New()
			m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(tt.actorRole, nil)

			// when
			err := svc.SetUserRole(context.Background(), actor, target, tt.granted)

			// then
			assert.ErrorIs(t, err, ErrRoleOutranksActor)
		})
	}
}

func TestSetUserRole_UnknownRoleRejected(t *testing.T) {
	// given
	tests := []struct {
		name    string
		granted role.Role
	}{
		{name: "invented role", granted: role.Role("owner")},
		{name: "empty role", granted: role.Role("")},
		{name: "case mismatch", granted: role.Role("Admin")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newTestService(t)
			actor := uuid.New()
			target := uuid.New()

			// when
			err := svc.SetUserRole(context.Background(), actor, target, tt.granted)

			// then
			assert.ErrorIs(t, err, ErrUnknownRole)
		})
	}
}

func TestSetUserRole_ProtectedEqualRank(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleAdmin, nil).Twice()
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(&model.User{ID: target, Role: string(role.RoleAdmin)}, nil)

	// when
	err := svc.SetUserRole(context.Background(), actor, target, role.RoleModerator)

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestSetUserRole_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleSuperAdmin, nil).Twice()
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(&model.User{ID: target}, nil)
	m.roleRepo.EXPECT().SetRole(mock.Anything, spec.UserRoleSpec{UserID: target, Role: role.RoleAdmin}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionSetRole, TargetType: audit.TargetUser, TargetID: target.String(), Details: "admin", SubjectID: target}).Return(nil)

	// when
	err := svc.SetUserRole(context.Background(), actor, target, role.RoleAdmin)

	// then
	require.NoError(t, err)
}

func TestSetUserRole_SetRoleError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleSuperAdmin, nil).Twice()
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(&model.User{ID: target}, nil)
	m.roleRepo.EXPECT().SetRole(mock.Anything, mock.Anything).Return(errors.New("boom"))

	// when
	err := svc.SetUserRole(context.Background(), actor, target, role.RoleModerator)

	// then
	require.Error(t, err)
}

func TestGuardedAction_AFailedTargetLookupRefusesTheActionInsteadOfRankingAsNoRole(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleAdmin, nil)
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(nil, errors.New("db down"))

	// when
	err := svc.BanUser(context.Background(), actor, target, "spam")

	// then the strict mocks see no ban, and the failure is reported as a failure
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrProtectedUser)
}

func TestRemoveUserRole_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, role.RoleModerator)
	m.roleRepo.EXPECT().RemoveRole(mock.Anything, spec.UserRoleSpec{UserID: target, Role: role.RoleModerator}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionRemoveRole, TargetType: audit.TargetUser, TargetID: target.String(), Details: "moderator", SubjectID: target}).Return(nil)

	// when
	err := svc.RemoveUserRole(context.Background(), actor, target, role.RoleModerator)

	// then
	require.NoError(t, err)
}

func TestRemoveUserRole_Protected(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, role.RoleAdmin)

	// when
	err := svc.RemoveUserRole(context.Background(), actor, target, role.RoleAdmin)

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestRemoveUserRole_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, role.RoleModerator)
	m.roleRepo.EXPECT().RemoveRole(mock.Anything, mock.Anything).Return(errors.New("boom"))

	// when
	err := svc.RemoveUserRole(context.Background(), actor, target, role.RoleModerator)

	// then
	require.Error(t, err)
}

func TestSetUserEmail_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleAdmin, nil)
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(&model.User{ID: target, Email: "old@example.com"}, nil)
	m.authSvc.EXPECT().SetEmail(mock.Anything, target, "new@example.com").Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionSetUserEmail, TargetType: audit.TargetUser, TargetID: target.String(), Details: "old@example.com -> new@example.com", SubjectID: target}).Return(nil)

	// when
	err := svc.SetUserEmail(context.Background(), actor, target, "new@example.com")

	// then
	require.NoError(t, err)
}

func TestSetUserEmail_Protected(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, role.RoleModerator)

	// when
	err := svc.SetUserEmail(context.Background(), actor, target, "new@example.com")

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestSetUserEmail_AuthErrorPropagates(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.authSvc.EXPECT().SetEmail(mock.Anything, target, "taken@example.com").Return(auth.ErrEmailTaken)

	// when
	err := svc.SetUserEmail(context.Background(), actor, target, "taken@example.com")

	// then
	assert.ErrorIs(t, err, auth.ErrEmailTaken)
}

func TestVerifyUserEmail_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.authSvc.EXPECT().MarkEmailVerified(mock.Anything, target).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionVerifyUserEmail, TargetType: audit.TargetUser, TargetID: target.String(), SubjectID: target}).Return(nil)

	// when
	err := svc.VerifyUserEmail(context.Background(), actor, target)

	// then
	require.NoError(t, err)
}

func TestUnverifyUserEmail_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.authSvc.EXPECT().MarkEmailUnverified(mock.Anything, target).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionUnverifyUserEmail, TargetType: audit.TargetUser, TargetID: target.String(), SubjectID: target}).Return(nil)

	// when
	err := svc.UnverifyUserEmail(context.Background(), actor, target)

	// then
	require.NoError(t, err)
}

func TestUnverifyUserEmail_AlreadyUnverified(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.authSvc.EXPECT().MarkEmailUnverified(mock.Anything, target).Return(auth.ErrEmailNotVerified)

	// when
	err := svc.UnverifyUserEmail(context.Background(), actor, target)

	// then
	assert.ErrorIs(t, err, auth.ErrEmailNotVerified)
}

func TestSetUserDisplayName_ClampsAndAudits(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleAdmin, nil)
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(&model.User{ID: target, DisplayName: "Old"}, nil)
	m.userRepo.EXPECT().SetDisplayName(mock.Anything, spec.UserDisplayNameUpdate{UserID: target, DisplayName: "New Name"}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionSetDisplayName, TargetType: audit.TargetUser, TargetID: target.String(), Details: "Old -> New Name", SubjectID: target}).Return(nil)

	// when
	err := svc.SetUserDisplayName(context.Background(), actor, target, "  New Name  ")

	// then
	require.NoError(t, err)
}

func TestSetUserDisplayName_RejectsEmpty(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")

	// when
	err := svc.SetUserDisplayName(context.Background(), actor, target, "   ")

	// then
	assert.ErrorIs(t, err, ErrEmptyDisplayName)
}

func TestSetDisplayNameLocked_AuditsPerDirection(t *testing.T) {
	tests := []struct {
		name   string
		locked bool
		action audit.Action
	}{
		{name: "locking", locked: true, action: audit.ActionLockDisplayName},
		{name: "unlocking", locked: false, action: audit.ActionUnlockDisplayName},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestService(t)
			actor := uuid.New()
			target := uuid.New()
			expectRoles(m, actor, role.RoleAdmin, target, "")
			m.userRepo.EXPECT().SetDisplayNameLocked(mock.Anything, spec.UserDisplayNameLockUpdate{UserID: target, Locked: tt.locked}).Return(nil)
			m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: tt.action, TargetType: audit.TargetUser, TargetID: target.String(), SubjectID: target}).Return(nil)

			// when
			err := svc.SetDisplayNameLocked(context.Background(), actor, target, tt.locked)

			// then
			require.NoError(t, err)
		})
	}
}

func TestForceLogout_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.authSvc.EXPECT().LogoutEverywhere(mock.Anything, target).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionForceLogout, TargetType: audit.TargetUser, TargetID: target.String(), SubjectID: target}).Return(nil)

	// when
	err := svc.ForceLogout(context.Background(), actor, target)

	// then
	require.NoError(t, err)
}

func TestForceLogout_SessionErrorFails(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.authSvc.EXPECT().LogoutEverywhere(mock.Anything, target).Return(errors.New("boom"))

	// when
	err := svc.ForceLogout(context.Background(), actor, target)

	// then
	require.Error(t, err)
}

func TestBanUser_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, "")
	m.userRepo.EXPECT().BanUser(mock.Anything, spec.UserBan{UserID: target, BannedBy: actor, Reason: "spam"}).Return(nil)
	m.authSvc.EXPECT().LogoutEverywhere(mock.Anything, target).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionBanUser, TargetType: audit.TargetUser, TargetID: target.String(), Details: "spam", SubjectID: target}).Return(nil)

	// when
	err := svc.BanUser(context.Background(), actor, target, "spam")

	// then
	require.NoError(t, err)
}

func TestBanUser_SessionDeleteErrorSwallowed(t *testing.T) {
	// given a ban that is stored, so every later request is refused even with the session left behind
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, "")
	m.userRepo.EXPECT().BanUser(mock.Anything, mock.Anything).Return(nil)
	m.authSvc.EXPECT().LogoutEverywhere(mock.Anything, target).Return(errors.New("boom"))
	m.auditRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	// when
	err := svc.BanUser(context.Background(), actor, target, "spam")

	// then
	require.NoError(t, err)
}

func TestBanUser_Protected(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, role.RoleWrangler)

	// when
	err := svc.BanUser(context.Background(), actor, target, "spam")

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestBanUser_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, "")
	m.userRepo.EXPECT().BanUser(mock.Anything, mock.Anything).Return(errors.New("boom"))

	// when
	err := svc.BanUser(context.Background(), actor, target, "spam")

	// then
	require.Error(t, err)
}

func TestUnbanUser_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, "")
	m.userRepo.EXPECT().UnbanUser(mock.Anything, target).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionUnbanUser, TargetType: audit.TargetUser, TargetID: target.String(), SubjectID: target}).Return(nil)

	// when
	err := svc.UnbanUser(context.Background(), actor, target)

	// then
	require.NoError(t, err)
}

func TestUnbanUser_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, "")
	m.userRepo.EXPECT().UnbanUser(mock.Anything, target).Return(errors.New("boom"))

	// when
	err := svc.UnbanUser(context.Background(), actor, target)

	// then
	require.Error(t, err)
}

func TestUnbanUser_ProtectedOutranksActor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, role.RoleAdmin)

	// when
	err := svc.UnbanUser(context.Background(), actor, target)

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestLockUser_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, "")
	m.userRepo.EXPECT().LockUser(mock.Anything, spec.UserLock{UserID: target, LockedBy: actor, Reason: "cooling off"}).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionLockUser, TargetType: audit.TargetUser, TargetID: target.String(), Details: "cooling off", SubjectID: target}).Return(nil)

	// when
	err := svc.LockUser(context.Background(), actor, target, "cooling off")

	// then
	require.NoError(t, err)
}

func TestUnlockUser_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, "")
	m.userRepo.EXPECT().UnlockUser(mock.Anything, target).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionUnlockUser, TargetType: audit.TargetUser, TargetID: target.String(), SubjectID: target}).Return(nil)

	// when
	err := svc.UnlockUser(context.Background(), actor, target)

	// then
	require.NoError(t, err)
}

func TestUnlockUser_ProtectedOutranksActor(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleModerator, target, role.RoleSuperAdmin)

	// when
	err := svc.UnlockUser(context.Background(), actor, target)

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestDeleteUser_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleAdmin, nil)
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(&model.User{ID: target, Username: "spammer"}, nil)
	m.userRepo.EXPECT().RemoveAccount(mock.Anything, spec.AccountDeletion{
		UserID: target,
		Audit:  audit.NewEntry{ActorID: actor, Action: audit.ActionDeleteUser, TargetType: audit.TargetUser, TargetID: target.String(), Details: "username=spammer"},
	}).Return(nil)
	m.authSvc.EXPECT().LogoutEverywhere(mock.Anything, target).Return(nil)

	// when
	err := svc.DeleteUser(context.Background(), actor, target)

	// then
	require.NoError(t, err)
}

func TestDeleteUser_AFailedUserLookupRefusesTheDelete(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	m.roleRepo.EXPECT().GetRole(mock.Anything, actor).Return(role.RoleAdmin, nil)
	m.userRepo.EXPECT().GetByID(mock.Anything, target).Return(nil, sql.ErrConnDone)

	// when
	err := svc.DeleteUser(context.Background(), actor, target)

	// then
	assert.ErrorIs(t, err, sql.ErrConnDone)
}

func TestDeleteUser_Protected(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, role.RoleAdmin)

	// when
	err := svc.DeleteUser(context.Background(), actor, target)

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestDeleteUser_RepoError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.userRepo.EXPECT().RemoveAccount(mock.Anything, mock.MatchedBy(func(s spec.AccountDeletion) bool { return s.UserID == target })).Return(errors.New("boom"))

	// when
	err := svc.DeleteUser(context.Background(), actor, target)

	// then
	require.Error(t, err)
}

func TestResetUserPassword_OK(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")

	var stored string
	m.userRepo.EXPECT().SetPasswordHash(mock.Anything, mock.Anything).Run(func(_ context.Context, s spec.UserPasswordHashUpdate, _ ...*sql.Tx) {
		stored = s.PasswordHash
	}).Return(nil)
	m.authSvc.EXPECT().LogoutEverywhere(mock.Anything, target).Return(nil)
	m.auditRepo.EXPECT().Create(mock.Anything, audit.NewEntry{ActorID: actor, Action: audit.ActionResetPassword, TargetType: audit.TargetUser, TargetID: target.String(), SubjectID: target}).Return(nil)

	// when
	got, err := svc.ResetUserPassword(context.Background(), actor, target)

	// then the stored hash is argon2id of the password handed back, never the password itself
	require.NoError(t, err)
	assert.Len(t, got, 16)
	assert.NotContains(t, stored, got)
	matches, err := password.Verify(context.Background(), stored, got)
	require.NoError(t, err)
	assert.True(t, matches)
}

func TestResetUserPassword_SessionDeleteErrorSwallowed(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.userRepo.EXPECT().SetPasswordHash(mock.Anything, mock.Anything).Return(nil)
	m.authSvc.EXPECT().LogoutEverywhere(mock.Anything, target).Return(errors.New("boom"))
	m.auditRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	// when
	got, err := svc.ResetUserPassword(context.Background(), actor, target)

	// then
	require.NoError(t, err)
	assert.NotEmpty(t, got)
}

func TestResetUserPassword_Protected(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, role.RoleSuperAdmin)

	// when
	_, err := svc.ResetUserPassword(context.Background(), actor, target)

	// then
	assert.ErrorIs(t, err, ErrProtectedUser)
}

func TestResetUserPassword_SetPasswordError(t *testing.T) {
	// given
	svc, m := newTestService(t)
	actor := uuid.New()
	target := uuid.New()
	expectRoles(m, actor, role.RoleAdmin, target, "")
	m.userRepo.EXPECT().SetPasswordHash(mock.Anything, mock.Anything).Return(errors.New("boom"))

	// when
	got, err := svc.ResetUserPassword(context.Background(), actor, target)

	// then
	require.Error(t, err)
	assert.Empty(t, got)
}

func TestGetUserAuditLog_ScopesToTarget(t *testing.T) {
	// given
	svc, m := newTestService(t)
	target := uuid.New()
	page := bounds.NewPage(20, 0)
	m.auditRepo.EXPECT().ListForUser(mock.Anything, spec.AuditLogUserListing{UserID: target, Page: page}).Return([]audit.Entry{
		{ID: 1, Action: audit.ActionBanUser, TargetID: target.String()},
	}, 1, nil)

	// when
	got, err := svc.GetUserAuditLog(context.Background(), target, page)

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, got.Total)
	require.Len(t, got.Entries, 1)
	assert.Equal(t, string(audit.ActionBanUser), got.Entries[0].Action)
}
