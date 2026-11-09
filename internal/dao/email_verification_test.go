package dao_test

import (
	"context"
	"testing"
	"time"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmailVerification_CreateAndGet(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos, daotest.WithUsername("verifyuser"))
	expiresAt := time.Now().Add(24 * time.Hour)

	// when
	err := repos.EmailVerification.Create(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-abc", UserID: user.ID, ExpiresAt: expiresAt})
	require.NoError(t, err)
	got, err := repos.EmailVerification.GetByTokenHash(context.Background(), "vhash-abc")

	// then
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, user.ID, got.UserID)
	assert.Equal(t, user.Email, got.CurrentEmail)
	assert.Nil(t, got.UsedAt)
	assert.WithinDuration(t, expiresAt, got.ExpiresAt, time.Second)
}

func TestEmailVerification_StoresThePendingAddress(t *testing.T) {
	tests := []struct {
		name    string
		pending string
	}{
		{name: "a change carries the new address", pending: "new@example.com"},
		{name: "a plain verification carries none", pending: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			repos := daotest.NewRepos(t)
			user := daotest.CreateUser(t, repos)

			// when
			require.NoError(t, repos.EmailVerification.Issue(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-pending", UserID: user.ID, PendingEmail: tc.pending, ExpiresAt: time.Now().Add(time.Hour)}))
			got, err := repos.EmailVerification.GetByTokenHash(context.Background(), "vhash-pending")

			// then
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.pending, got.PendingEmail)
		})
	}
}

func TestEmailVerification_DeletePendingEmailChangesForUser(t *testing.T) {
	// given an unused change, a used change and an unused plain verification
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	require.NoError(t, repos.EmailVerification.Create(ctx, spec.NewEmailVerification{TokenHash: "vhash-change", UserID: user.ID, PendingEmail: "new@example.com", ExpiresAt: time.Now().Add(time.Hour)}))
	require.NoError(t, repos.EmailVerification.Create(ctx, spec.NewEmailVerification{TokenHash: "vhash-done", UserID: user.ID, PendingEmail: "old@example.com", ExpiresAt: time.Now().Add(time.Hour)}))
	require.NoError(t, repos.EmailVerification.MarkUsed(ctx, "vhash-done"))
	require.NoError(t, repos.EmailVerification.Create(ctx, spec.NewEmailVerification{TokenHash: "vhash-plain", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))

	// when
	err := repos.EmailVerification.DeletePendingEmailChangesForUser(ctx, user.ID)

	// then only the unused change is gone
	require.NoError(t, err)
	change, err := repos.EmailVerification.GetByTokenHash(ctx, "vhash-change")
	require.NoError(t, err)
	assert.Nil(t, change)
	done, err := repos.EmailVerification.GetByTokenHash(ctx, "vhash-done")
	require.NoError(t, err)
	assert.NotNil(t, done)
	plain, err := repos.EmailVerification.GetByTokenHash(ctx, "vhash-plain")
	require.NoError(t, err)
	assert.NotNil(t, plain)
}

func TestEmailVerification_GetMissingReturnsNil(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)

	// when
	got, err := repos.EmailVerification.GetByTokenHash(context.Background(), "nope")

	// then
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestEmailVerification_MarkUsed(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos, daotest.WithUsername("verifyused"))
	require.NoError(t, repos.EmailVerification.Create(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-used", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))

	// when
	err := repos.EmailVerification.MarkUsed(context.Background(), "vhash-used")
	require.NoError(t, err)
	got, err := repos.EmailVerification.GetByTokenHash(context.Background(), "vhash-used")

	// then
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.NotNil(t, got.UsedAt)
}

func TestEmailVerification_DeleteUnusedForUser(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos, daotest.WithUsername("verifyclear"))
	require.NoError(t, repos.EmailVerification.Create(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-old", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))
	require.NoError(t, repos.EmailVerification.MarkUsed(context.Background(), "vhash-old"))
	require.NoError(t, repos.EmailVerification.Create(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-new", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))

	// when
	err := repos.EmailVerification.DeleteUnusedForUser(context.Background(), user.ID)
	require.NoError(t, err)

	// then
	used, err := repos.EmailVerification.GetByTokenHash(context.Background(), "vhash-old")
	require.NoError(t, err)
	assert.NotNil(t, used)

	unused, err := repos.EmailVerification.GetByTokenHash(context.Background(), "vhash-new")
	require.NoError(t, err)
	assert.Nil(t, unused)
}

func TestUserDAO_SetEmailAndVerify(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos, daotest.WithUsername("emailflow"))

	// when
	require.NoError(t, repos.User.SetEmail(context.Background(), spec.UserEmailUpdate{UserID: user.ID, Email: "flow@example.com"}))
	afterSet, err := repos.User.GetByID(context.Background(), user.ID)
	require.NoError(t, err)

	require.NoError(t, repos.User.MarkEmailVerified(context.Background(), user.ID))
	afterVerify, err := repos.User.GetByID(context.Background(), user.ID)
	require.NoError(t, err)

	// then
	assert.Equal(t, "flow@example.com", afterSet.Email)
	assert.False(t, afterSet.EmailVerified)
	assert.True(t, afterVerify.EmailVerified)
}

func TestUserDAO_EmailInUse(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos, daotest.WithUsername("taken"), daotest.WithEmail("taken@example.com"))

	// when / then
	inUse, err := repos.User.EmailInUse(context.Background(), spec.UserEmailFilter{Email: "Taken@example.com", ExcludeUserID: uuid.Nil})
	require.NoError(t, err)
	assert.True(t, inUse)

	excludedSelf, err := repos.User.EmailInUse(context.Background(), spec.UserEmailFilter{Email: "taken@example.com", ExcludeUserID: user.ID})
	require.NoError(t, err)
	assert.False(t, excludedSelf)

	other, err := repos.User.EmailInUse(context.Background(), spec.UserEmailFilter{Email: "free@example.com", ExcludeUserID: uuid.Nil})
	require.NoError(t, err)
	assert.False(t, other)
}

func TestSessionAuthState_RequiresEmailVerificationUntilVerified(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos, daotest.WithUsername("graceuser"))
	token := daotest.CreateSession(t, repos, user.ID)

	// when
	before, err := repos.Session.GetAuthState(context.Background(), token)
	require.NoError(t, err)

	require.NoError(t, repos.User.MarkEmailVerified(context.Background(), user.ID))
	after, err := repos.Session.GetAuthState(context.Background(), token)
	require.NoError(t, err)

	// then
	assert.True(t, before.RequiresEmailVerification)
	assert.False(t, after.RequiresEmailVerification)
}

func TestEmailVerification_CleanExpiredRemovesOnlyExpiredTokens(t *testing.T) {
	// given a live link, an expired link and an expired email change
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos, daotest.WithUsername("expiredverify"))
	require.NoError(t, repos.EmailVerification.Create(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-live", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))
	require.NoError(t, repos.EmailVerification.Create(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-expired", UserID: user.ID, ExpiresAt: time.Now().Add(-time.Hour)}))
	require.NoError(t, repos.EmailVerification.Create(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-change", UserID: user.ID, PendingEmail: "new@example.com", ExpiresAt: time.Now().Add(-time.Hour)}))

	// when
	removed, err := repos.EmailVerification.CleanExpired(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, removed)
	live, err := repos.EmailVerification.GetByTokenHash(context.Background(), "vhash-live")
	require.NoError(t, err)
	assert.NotNil(t, live)
}

func TestEmailVerification_IssueReplacesUnusedTokens(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos, daotest.WithUsername("verifyissue"))
	require.NoError(t, repos.EmailVerification.Create(context.Background(), spec.NewEmailVerification{TokenHash: "vhash-stale", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}))

	// when
	err := repos.EmailVerification.Issue(context.Background(), spec.NewEmailVerification{
		TokenHash: "vhash-fresh",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})

	// then
	require.NoError(t, err)

	stale, err := repos.EmailVerification.GetByTokenHash(context.Background(), "vhash-stale")
	require.NoError(t, err)
	assert.Nil(t, stale)

	fresh, err := repos.EmailVerification.GetByTokenHash(context.Background(), "vhash-fresh")
	require.NoError(t, err)
	require.NotNil(t, fresh)
	assert.Equal(t, user.ID, fresh.UserID)
}
