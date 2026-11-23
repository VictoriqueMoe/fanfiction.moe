package dao_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sessionUser(t *testing.T, repos *repository.Repositories, token string) *model.User {
	t.Helper()

	user, err := repos.Session.GetUser(context.Background(), token)
	require.NoError(t, err)

	return user
}

func TestSessionDAO_CreateAndGet(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	token := uuid.NewString()

	// when
	err := repos.Session.Create(context.Background(), spec.NewSession{Token: token, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)})

	// then
	require.NoError(t, err)
	got := sessionUser(t, repos, token)
	require.NotNil(t, got)
	assert.Equal(t, user.ID, got.ID)
	assert.Equal(t, user.Username, got.Username)
}

func TestSessionDAO_GetUser(t *testing.T) {
	tests := []struct {
		name    string
		arrange func(t *testing.T, repos *repository.Repositories, userID uuid.UUID)
		check   func(t *testing.T, got *model.User)
	}{
		{
			name: "a banned member",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				require.NoError(t, repos.User.BanUser(context.Background(), spec.UserBan{UserID: userID, BannedBy: userID, Reason: "spam"}))
			},
			check: func(t *testing.T, got *model.User) {
				assert.NotNil(t, got.BannedAt)
			},
		},
		{
			name: "a locked member",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				require.NoError(t, repos.User.LockUser(context.Background(), spec.UserLock{UserID: userID, LockedBy: userID, Reason: "cool off"}))
			},
			check: func(t *testing.T, got *model.User) {
				assert.NotNil(t, got.LockedAt)
			},
		},
		{
			name: "an unverified member past the grace period",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				_, err := repos.DB().ExecContext(context.Background(), `UPDATE users SET email_verified = FALSE, verify_grace_until = NOW() - INTERVAL '1 day' WHERE id = $1`, userID)
				require.NoError(t, err)
			},
			check: func(t *testing.T, got *model.User) {
				assert.True(t, got.MustVerifyEmail(time.Now()))
			},
		},
		{
			name: "an unverified member still inside the grace period",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				_, err := repos.DB().ExecContext(context.Background(), `UPDATE users SET email_verified = FALSE, verify_grace_until = NOW() + INTERVAL '1 day' WHERE id = $1`, userID)
				require.NoError(t, err)
			},
			check: func(t *testing.T, got *model.User) {
				assert.False(t, got.MustVerifyEmail(time.Now()))
			},
		},
		{
			name: "a member who hides Mature stories and reads only some languages",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				_, err := repos.DB().ExecContext(context.Background(), `UPDATE users SET hide_mature = TRUE, story_languages = '{en,de}' WHERE id = $1`, userID)
				require.NoError(t, err)
			},
			check: func(t *testing.T, got *model.User) {
				assert.True(t, got.HideMature)
				assert.Equal(t, []string{"en", "de"}, got.StoryLanguages)
			},
		},
		{
			name: "a moderator comes with their role's permissions",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				_, err := repos.DB().ExecContext(context.Background(), `INSERT INTO user_roles (user_id, role) VALUES ($1, 'moderator')`, userID)
				require.NoError(t, err)
			},
			check: func(t *testing.T, got *model.User) {
				assert.Equal(t, "moderator", got.Role)
				assert.Contains(t, got.RolePermissions, "view_admin_panel")
			},
		},
		{
			name: "a member with no role has no permissions",
			arrange: func(*testing.T, *repository.Repositories, uuid.UUID) {
			},
			check: func(t *testing.T, got *model.User) {
				assert.Empty(t, got.RolePermissions)
			},
		},
		{
			name: "an admins-only permission planted in a role's rows is never granted",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				_, err := repos.DB().ExecContext(context.Background(), `INSERT INTO user_roles (user_id, role) VALUES ($1, 'wrangler')`, userID)
				require.NoError(t, err)
				_, err = repos.DB().ExecContext(context.Background(), `INSERT INTO role_permissions (role, permission) VALUES ('wrangler', 'manage_settings')`)
				require.NoError(t, err)
			},
			check: func(t *testing.T, got *model.User) {
				assert.NotContains(t, got.RolePermissions, "manage_settings")
				assert.Contains(t, got.RolePermissions, "wrangle_categories")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			repos := daotest.NewRepos(t)
			user := daotest.CreateUser(t, repos)
			token := uuid.NewString()
			require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: token, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))
			tc.arrange(t, repos, user.ID)

			// when
			got := sessionUser(t, repos, token)

			// then
			require.NotNil(t, got)
			assert.Equal(t, user.ID, got.ID)
			tc.check(t, got)
		})
	}
}

func TestSessionDAO_GetUser_AdminsHoldEveryPermissionWithoutAnyRows(t *testing.T) {
	for _, held := range []string{"admin", "super_admin"} {
		t.Run(held, func(t *testing.T) {
			// given
			repos := daotest.NewRepos(t)
			user := daotest.CreateUser(t, repos)
			token := uuid.NewString()
			require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: token, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))
			_, err := repos.DB().ExecContext(context.Background(), `INSERT INTO user_roles (user_id, role) VALUES ($1, $2)`, user.ID, held)
			require.NoError(t, err)

			every, err := repos.Permission.ListPermissions(context.Background())
			require.NoError(t, err)
			want := make([]string, len(every))
			for i, def := range every {
				want[i] = def.Name
			}

			// when
			got := sessionUser(t, repos, token)

			// then admins-only permissions come too
			require.NotNil(t, got)
			assert.ElementsMatch(t, want, got.RolePermissions)
			assert.Contains(t, got.RolePermissions, "manage_settings")
		})
	}
}

func TestSessionDAO_GetUser_FindsNobodyForAnUnknownOrExpiredToken(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	expired := uuid.NewString()
	require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: expired, UserID: user.ID, ExpiresAt: time.Now().Add(-time.Minute)}))

	// when
	unknown := sessionUser(t, repos, "does-not-exist")
	lapsed := sessionUser(t, repos, expired)

	// then
	assert.Nil(t, unknown)
	assert.Nil(t, lapsed)
}

func TestSessionDAO_StoresTokenHashedAtRest(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	token := uuid.NewString()
	expected := sha256.Sum256([]byte(token))

	// when
	require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: token, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))

	// then
	var stored string
	require.NoError(t, repos.DB().QueryRowContext(context.Background(),
		`SELECT token FROM sessions WHERE user_id = $1`, user.ID,
	).Scan(&stored))
	assert.NotEqual(t, token, stored)
	assert.Equal(t, hex.EncodeToString(expected[:]), stored)
}

func TestSessionDAO_DeleteAllForUserExcept_KeepsPresentedToken(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	keep := uuid.NewString()
	drop := uuid.NewString()
	require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: keep, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))
	require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: drop, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))

	// when
	require.NoError(t, repos.Session.DeleteAllForUserExcept(context.Background(), spec.SessionDeletionExcept{UserID: user.ID, KeepToken: keep}))

	// then
	kept := sessionUser(t, repos, keep)
	require.NotNil(t, kept)
	assert.Equal(t, user.ID, kept.ID)
	assert.Nil(t, sessionUser(t, repos, drop))
}

func TestSessionDAO_Delete(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	token := daotest.CreateSession(t, repos, user.ID)

	// when
	err := repos.Session.Delete(context.Background(), token)

	// then
	require.NoError(t, err)
	assert.Nil(t, sessionUser(t, repos, token))
}

func TestSessionDAO_DeleteAllForUser(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	other := daotest.CreateUser(t, repos)
	tokenA := daotest.CreateSession(t, repos, user.ID)
	tokenB := daotest.CreateSession(t, repos, user.ID)
	tokenC := daotest.CreateSession(t, repos, other.ID)

	// when
	err := repos.Session.DeleteAllForUser(context.Background(), user.ID)

	// then
	require.NoError(t, err)
	assert.Nil(t, sessionUser(t, repos, tokenA))
	assert.Nil(t, sessionUser(t, repos, tokenB))
	assert.NotNil(t, sessionUser(t, repos, tokenC))
}

func TestSessionDAO_DeleteAllForUserExcept(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	other := daotest.CreateUser(t, repos)
	current := daotest.CreateSession(t, repos, user.ID)
	stale := daotest.CreateSession(t, repos, user.ID)
	foreign := daotest.CreateSession(t, repos, other.ID)

	// when
	err := repos.Session.DeleteAllForUserExcept(context.Background(), spec.SessionDeletionExcept{UserID: user.ID, KeepToken: current})

	// then
	require.NoError(t, err)
	assert.NotNil(t, sessionUser(t, repos, current))
	assert.Nil(t, sessionUser(t, repos, stale))
	assert.NotNil(t, sessionUser(t, repos, foreign))
}

func TestSessionDAO_CleanExpired(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	freshToken := uuid.NewString()
	staleToken := uuid.NewString()
	require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: freshToken, UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))
	require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: staleToken, UserID: user.ID, ExpiresAt: time.Now().Add(-time.Hour)}))

	// when
	removed, err := repos.Session.CleanExpired(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, removed)
	assert.NotNil(t, sessionUser(t, repos, freshToken))
	assert.Nil(t, sessionUser(t, repos, staleToken))
}

func TestSessionDAO_CleanExpired_NothingToRemove(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: uuid.NewString(), UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))

	// when
	removed, err := repos.Session.CleanExpired(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 0, removed)
}
