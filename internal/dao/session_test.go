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

func TestSessionDAO_CreateAndGet(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	token := uuid.NewString()
	expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Second)

	// when
	err := repos.Session.Create(context.Background(), spec.NewSession{Token: token, UserID: user.ID, ExpiresAt: expiresAt})

	// then
	require.NoError(t, err)
	got, err := repos.Session.GetAuthState(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, user.ID, got.UserID)
	assert.Equal(t, user.Username, got.Username)
	assert.WithinDuration(t, expiresAt, got.ExpiresAt, time.Second)
}

func TestSessionDAO_GetAuthState(t *testing.T) {
	tests := []struct {
		name    string
		arrange func(t *testing.T, repos *repository.Repositories, userID uuid.UUID)
		want    func(userID uuid.UUID) model.SessionAuthState
	}{
		{
			name: "a verified member in good standing",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				require.NoError(t, repos.User.MarkEmailVerified(context.Background(), userID))
			},
			want: func(userID uuid.UUID) model.SessionAuthState {
				return model.SessionAuthState{UserID: userID}
			},
		},
		{
			name: "a banned member",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				require.NoError(t, repos.User.MarkEmailVerified(context.Background(), userID))
				require.NoError(t, repos.User.BanUser(context.Background(), spec.UserBan{UserID: userID, BannedBy: userID, Reason: "spam"}))
			},
			want: func(userID uuid.UUID) model.SessionAuthState {
				return model.SessionAuthState{UserID: userID, Banned: true}
			},
		},
		{
			name: "a locked member",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				require.NoError(t, repos.User.MarkEmailVerified(context.Background(), userID))
				require.NoError(t, repos.User.LockUser(context.Background(), spec.UserLock{UserID: userID, LockedBy: userID, Reason: "cool off"}))
			},
			want: func(userID uuid.UUID) model.SessionAuthState {
				return model.SessionAuthState{UserID: userID, Locked: true}
			},
		},
		{
			name: "an unverified member still inside the grace period",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				_, err := repos.DB().ExecContext(context.Background(), `UPDATE users SET verify_grace_until = NOW() + INTERVAL '1 day' WHERE id = $1`, userID)
				require.NoError(t, err)
			},
			want: func(userID uuid.UUID) model.SessionAuthState {
				return model.SessionAuthState{UserID: userID}
			},
		},
		{
			name: "an unverified member past the grace period",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				_, err := repos.DB().ExecContext(context.Background(), `UPDATE users SET verify_grace_until = NOW() - INTERVAL '1 day' WHERE id = $1`, userID)
				require.NoError(t, err)
			},
			want: func(userID uuid.UUID) model.SessionAuthState {
				return model.SessionAuthState{UserID: userID, RequiresEmailVerification: true}
			},
		},
		{
			name: "a member who hides Mature stories and reads only some languages",
			arrange: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID) {
				require.NoError(t, repos.User.MarkEmailVerified(context.Background(), userID))
				_, err := repos.DB().ExecContext(context.Background(), `UPDATE users SET hide_mature = TRUE, story_languages = '{en,de}' WHERE id = $1`, userID)
				require.NoError(t, err)
			},
			want: func(userID uuid.UUID) model.SessionAuthState {
				return model.SessionAuthState{UserID: userID, HideMature: true, StoryLanguages: []string{"en", "de"}}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			repos := daotest.NewRepos(t)
			user := daotest.CreateUser(t, repos)
			token := uuid.NewString()
			expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
			require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: token, UserID: user.ID, ExpiresAt: expiresAt}))
			tc.arrange(t, repos, user.ID)

			// when
			got, err := repos.Session.GetAuthState(context.Background(), token)

			// then
			require.NoError(t, err)
			assert.WithinDuration(t, expiresAt, got.ExpiresAt, time.Second)
			got.ExpiresAt = time.Time{}
			want := tc.want(user.ID)
			want.Username = user.Username
			if want.StoryLanguages == nil {
				want.StoryLanguages = []string{}
			}
			assert.Equal(t, want, got)
		})
	}
}

func TestSessionDAO_GetAuthState_UnknownToken(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)

	// when
	_, err := repos.Session.GetAuthState(context.Background(), "does-not-exist")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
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
	got, err := repos.Session.GetAuthState(context.Background(), keep)
	require.NoError(t, err)
	assert.Equal(t, user.ID, got.UserID)
	_, err = repos.Session.GetAuthState(context.Background(), drop)
	require.Error(t, err)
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
	_, getErr := repos.Session.GetAuthState(context.Background(), token)
	require.Error(t, getErr)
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
	_, errA := repos.Session.GetAuthState(context.Background(), tokenA)
	_, errB := repos.Session.GetAuthState(context.Background(), tokenB)
	_, errC := repos.Session.GetAuthState(context.Background(), tokenC)
	assert.Error(t, errA)
	assert.Error(t, errB)
	assert.NoError(t, errC)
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
	_, currentErr := repos.Session.GetAuthState(context.Background(), current)
	_, staleErr := repos.Session.GetAuthState(context.Background(), stale)
	_, foreignErr := repos.Session.GetAuthState(context.Background(), foreign)
	assert.NoError(t, currentErr)
	assert.Error(t, staleErr)
	assert.NoError(t, foreignErr)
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
	_, freshErr := repos.Session.GetAuthState(context.Background(), freshToken)
	_, staleErr := repos.Session.GetAuthState(context.Background(), staleToken)
	assert.NoError(t, freshErr)
	assert.Error(t, staleErr)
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
