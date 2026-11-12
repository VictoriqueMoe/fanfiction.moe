package session

import (
	"context"
	"database/sql"
	"encoding/hex"
	"testing"
	"testing/synctest"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	testDurationDays = 30
	testToken        = "3f1c9a7e2b4d6f8091a3c5e7f9b1d3e5a7c9e1f3b5d7f9a1c3e5b7d9f1a3c5e7"
)

func newTestManager(t *testing.T) (*Manager, *repository.MockSessionRepository, *settings.MockService) {
	t.Helper()

	repo := repository.NewMockSessionRepository(t)
	settingsSvc := settings.NewMockService(t)

	return NewManager(repo, repository.NewMockUserRepository(t), authz.NewMockService(t), settingsSvc), repo, settingsSvc
}

func TestGetSelf_AnswersTheFieldsOnlyTheMemberSeesAndWhatTheyMayDo(t *testing.T) {
	// given
	users := repository.NewMockUserRepository(t)
	permissions := authz.NewMockService(t)
	mgr := NewManager(repository.NewMockSessionRepository(t), users, permissions, settings.NewMockService(t))
	userID := uuid.New()
	found := &model.User{ID: userID, Username: "alice", DisplayName: "Alice", DisplayNameLocked: true, EmailVerified: false, VerifyGraceUntil: "2026-11-02T12:00:00Z", EmailNotifications: true, DefaultProfileTab: "stories", Theme: "ink", Settings: model.UserSettings{Font: "lexend"}}
	users.EXPECT().GetByID(mock.Anything, userID).Return(found, nil)
	permissions.EXPECT().EffectivePermissions(mock.Anything, userID).Return([]authz.Permission{authz.PermWrangleCategories})

	// when
	got, err := mgr.GetSelf(context.Background(), userID)

	// then the member's saved settings and permissions come with them
	require.NoError(t, err)
	assert.True(t, got.Authenticated)
	assert.Equal(t, "alice", got.User.Username)
	assert.Equal(t, &dto.UserPrivateFields{DisplayNameLocked: true, EmailVerified: false, VerifyGraceUntil: "2026-11-02T12:00:00Z", EmailNotifications: true, DefaultProfileTab: "stories", Theme: "ink", Settings: dto.UserSettings{Font: "lexend"}}, got.Private)
	assert.Equal(t, []string{"wrangle_categories"}, got.Permissions)
}

func TestLogout_EndsTheSessionAndDisconnectsTheMember(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	disconnector := NewMockDisconnector(t)
	mgr.SetDisconnector(disconnector)
	userID := uuid.New()
	repo.EXPECT().Delete(mock.Anything, testToken).Return(nil)
	disconnector.EXPECT().DisconnectUser(userID).Return(1)

	// when
	err := mgr.Logout(context.Background(), testToken, userID)

	// then
	require.NoError(t, err)
}

func TestGetSelf_NotFound(t *testing.T) {
	// given
	users := repository.NewMockUserRepository(t)
	mgr := NewManager(repository.NewMockSessionRepository(t), users, authz.NewMockService(t), settings.NewMockService(t))
	userID := uuid.New()
	users.EXPECT().GetByID(mock.Anything, userID).Return(nil, nil)

	// when
	got, err := mgr.GetSelf(context.Background(), userID)

	// then
	require.ErrorIs(t, err, ErrUserNotFound)
	assert.Nil(t, got)
}

func TestIssue_DrawsA32ByteHexTokenThatExpiresAfterTheConfiguredDays(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// given
		mgr, _, settingsSvc := newTestManager(t)
		settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(testDurationDays)

		// when
		token, expiresAt, err := mgr.Issue(t.Context(), true)

		// then
		require.NoError(t, err)
		raw, decodeErr := hex.DecodeString(token)
		require.NoError(t, decodeErr)
		assert.Len(t, raw, 32)
		assert.Equal(t, time.Now().Add(testDurationDays*24*time.Hour), expiresAt)
	})
}

func TestIssue_FallsBackToThirtyDaysWhenTheDurationIsNotPositive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// given
		mgr, _, settingsSvc := newTestManager(t)
		settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(0)

		// when
		_, expiresAt, err := mgr.Issue(t.Context(), true)

		// then
		require.NoError(t, err)
		assert.Equal(t, time.Now().Add(30*24*time.Hour), expiresAt)
	})
}

func TestIssue_ExpiresAfterADayWithoutReadingTheSettingWhenNotRemembered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// given
		mgr, _, _ := newTestManager(t)

		// when
		token, expiresAt, err := mgr.Issue(t.Context(), false)

		// then
		require.NoError(t, err)
		assert.NotEmpty(t, token)
		assert.Equal(t, time.Now().Add(TransientLifetime), expiresAt)
	})
}

func TestIssue_DrawsAFreshTokenEachTime(t *testing.T) {
	// given
	mgr, _, settingsSvc := newTestManager(t)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(testDurationDays).Twice()

	// when
	first, _, firstErr := mgr.Issue(t.Context(), true)
	second, _, secondErr := mgr.Issue(t.Context(), true)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.NotEqual(t, first, second)
}

func TestCreate_StoresTheIssuedTokenForTheUser(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// given
		mgr, repo, settingsSvc := newTestManager(t)
		userID := uuid.New()
		settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(testDurationDays)

		var stored spec.NewSession
		repo.EXPECT().Create(mock.Anything, mock.AnythingOfType("spec.NewSession")).RunAndReturn(func(_ context.Context, s spec.NewSession, _ ...*sql.Tx) error {
			stored = s

			return nil
		})

		// when
		token, err := mgr.Create(t.Context(), spec.SessionGrant{UserID: userID, Remember: true})

		// then
		require.NoError(t, err)
		assert.Equal(t, spec.NewSession{Token: token, UserID: userID, ExpiresAt: time.Now().Add(testDurationDays * 24 * time.Hour)}, stored)
	})
}

func TestCreate_StoresAOneDaySessionWhenNotRemembered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// given
		mgr, repo, _ := newTestManager(t)
		userID := uuid.New()

		var stored spec.NewSession
		repo.EXPECT().Create(mock.Anything, mock.AnythingOfType("spec.NewSession")).RunAndReturn(func(_ context.Context, s spec.NewSession, _ ...*sql.Tx) error {
			stored = s

			return nil
		})

		// when
		token, err := mgr.Create(t.Context(), spec.SessionGrant{UserID: userID})

		// then
		require.NoError(t, err)
		assert.Equal(t, spec.NewSession{Token: token, UserID: userID, ExpiresAt: time.Now().Add(TransientLifetime)}, stored)
	})
}

func TestCreate_ReturnsTheRepositoryError(t *testing.T) {
	// given
	mgr, repo, settingsSvc := newTestManager(t)
	settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(testDurationDays)
	repo.EXPECT().Create(mock.Anything, mock.AnythingOfType("spec.NewSession")).Return(errDatabaseDown)

	// when
	token, err := mgr.Create(t.Context(), spec.SessionGrant{UserID: uuid.New(), Remember: true})

	// then
	require.ErrorIs(t, err, errDatabaseDown)
	assert.Empty(t, token)
}

func TestDelete_RevokesTheSession(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	repo.EXPECT().Delete(mock.Anything, testToken).Return(nil)

	// when
	err := mgr.Delete(t.Context(), testToken)

	// then
	require.NoError(t, err)
}

func TestDelete_RevokesNothingWithoutAToken(t *testing.T) {
	// given
	mgr, _, _ := newTestManager(t)

	// when
	err := mgr.Delete(t.Context(), "")

	// then
	require.NoError(t, err)
}

func TestDelete_ReturnsTheRepositoryError(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	repo.EXPECT().Delete(mock.Anything, testToken).Return(errDatabaseDown)

	// when
	err := mgr.Delete(t.Context(), testToken)

	// then
	require.ErrorIs(t, err, errDatabaseDown)
}

func TestDeleteAllForUserExcept_KeepsTheCurrentSession(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	deletion := spec.SessionDeletionExcept{UserID: uuid.New(), KeepToken: testToken}
	repo.EXPECT().DeleteAllForUserExcept(mock.Anything, deletion).Return(nil)

	// when
	err := mgr.DeleteAllForUserExcept(t.Context(), deletion)

	// then
	require.NoError(t, err)
}

func TestDeleteAllForUserExcept_RevokesEverySessionWithoutATokenToKeep(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	userID := uuid.New()
	repo.EXPECT().DeleteAllForUser(mock.Anything, userID).Return(nil)

	// when
	err := mgr.DeleteAllForUserExcept(t.Context(), spec.SessionDeletionExcept{UserID: userID})

	// then
	require.NoError(t, err)
}

func TestDeleteAllForUserExcept_ReturnsTheRepositoryError(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	deletion := spec.SessionDeletionExcept{UserID: uuid.New(), KeepToken: testToken}
	repo.EXPECT().DeleteAllForUserExcept(mock.Anything, deletion).Return(errDatabaseDown)

	// when
	err := mgr.DeleteAllForUserExcept(t.Context(), deletion)

	// then
	require.ErrorIs(t, err, errDatabaseDown)
}

func TestDeleteAllForUserExcept_ClosesTheUsersLiveSockets(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	disconnector := NewMockDisconnector(t)
	mgr.SetDisconnector(disconnector)
	deletion := spec.SessionDeletionExcept{UserID: uuid.New(), KeepToken: testToken}
	repo.EXPECT().DeleteAllForUserExcept(mock.Anything, deletion).Return(nil)
	disconnector.EXPECT().DisconnectUser(deletion.UserID).Return(1)

	// when
	err := mgr.DeleteAllForUserExcept(t.Context(), deletion)

	// then
	require.NoError(t, err)
}

func TestDeleteAllForUser_RevokesEverySessionAndClosesTheSockets(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	disconnector := NewMockDisconnector(t)
	mgr.SetDisconnector(disconnector)
	userID := uuid.New()
	repo.EXPECT().DeleteAllForUser(mock.Anything, userID).Return(nil)
	disconnector.EXPECT().DisconnectUser(userID).Return(2)

	// when
	err := mgr.DeleteAllForUser(t.Context(), userID)

	// then
	require.NoError(t, err)
}

func TestDeleteAllForUser_LeavesTheSocketsOpenWhenTheSessionsWereNotRevoked(t *testing.T) {
	// given
	mgr, repo, _ := newTestManager(t)
	mgr.SetDisconnector(NewMockDisconnector(t))
	userID := uuid.New()
	repo.EXPECT().DeleteAllForUser(mock.Anything, userID).Return(errDatabaseDown)

	// when
	err := mgr.DeleteAllForUser(t.Context(), userID)

	// then
	require.ErrorIs(t, err, errDatabaseDown)
}

func TestDisconnect_DoesNothingWithoutAHub(t *testing.T) {
	// given
	mgr, _, _ := newTestManager(t)

	// when
	mgr.Disconnect(uuid.New())

	// then nothing panics and no repository call is made
}

func TestAuthenticate(t *testing.T) {
	userID := uuid.New()
	live := model.SessionAuthState{UserID: userID, Username: "victorique", ExpiresAt: time.Now().Add(time.Hour), Locked: true, RequiresEmailVerification: true}
	expired := model.SessionAuthState{UserID: userID, ExpiresAt: time.Now().Add(-time.Minute)}
	banned := model.SessionAuthState{UserID: userID, ExpiresAt: time.Now().Add(time.Hour), Banned: true}

	tests := []struct {
		name       string
		state      model.SessionAuthState
		lookupErr  error
		wantRevoke bool
		revokeErr  error
		want       model.SessionAuthState
		wantErr    error
	}{
		{name: "a live session answers the account standing", state: live, want: live},
		{name: "an unknown session is refused with the lookup error", lookupErr: errDatabaseDown, wantErr: errDatabaseDown},
		{name: "an expired session is deleted and refused", state: expired, wantRevoke: true, wantErr: ErrSessionExpired},
		{name: "a banned account loses the session and is refused as banned", state: banned, wantRevoke: true, want: banned, wantErr: ErrSessionBanned},
		{name: "a failed revoke still refuses the ban", state: banned, wantRevoke: true, revokeErr: errDatabaseDown, want: banned, wantErr: ErrSessionBanned},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			mgr, repo, _ := newTestManager(t)
			repo.EXPECT().GetAuthState(mock.Anything, testToken).Return(tt.state, tt.lookupErr).Once()
			if tt.wantRevoke {
				repo.EXPECT().Delete(mock.Anything, testToken).Return(tt.revokeErr).Once()
			}

			// when
			got, err := mgr.Authenticate(t.Context(), testToken)

			// then
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Equal(t, tt.want, got)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
