package dao_test

import (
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

func logIn(t *testing.T, repos *repository.Repositories, userID uuid.UUID, lasts time.Duration) string {
	t.Helper()

	token := uuid.NewString()
	require.NoError(t, repos.Session.Create(t.Context(), spec.NewSession{Token: token, UserID: userID, ExpiresAt: time.Now().Add(lasts)}))

	return token
}

func registerPhone(t *testing.T, repos *repository.Repositories, id, token string) {
	t.Helper()

	require.NoError(t, repos.PushInstallation.Register(t.Context(), spec.NewPushInstallation{ID: id, SessionToken: token}))
}

func phonesOf(t *testing.T, repos *repository.Repositories, userIDs ...uuid.UUID) []model.PushInstallation {
	t.Helper()

	phones, err := repos.PushInstallation.ListForUsers(t.Context(), userIDs)
	require.NoError(t, err)

	return phones
}

func TestPushInstallation_FindsThePhonesOfEveryoneAsked(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	first, second, other := daotest.CreateUser(t, repos), daotest.CreateUser(t, repos), daotest.CreateUser(t, repos)
	registerPhone(t, repos, "first-phone", logIn(t, repos, first.ID, time.Hour))
	registerPhone(t, repos, "first-tablet", logIn(t, repos, first.ID, time.Hour))
	registerPhone(t, repos, "second-phone", logIn(t, repos, second.ID, time.Hour))
	registerPhone(t, repos, "other-phone", logIn(t, repos, other.ID, time.Hour))

	// when
	phones := phonesOf(t, repos, first.ID, second.ID)

	// then
	assert.ElementsMatch(t, []model.PushInstallation{
		{ID: "first-phone", UserID: first.ID},
		{ID: "first-tablet", UserID: first.ID},
		{ID: "second-phone", UserID: second.ID},
	}, phones)
}

func TestPushInstallation_FollowsThePhoneToItsNewLogin(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	before, after := daotest.CreateUser(t, repos), daotest.CreateUser(t, repos)
	registerPhone(t, repos, "phone", logIn(t, repos, before.ID, time.Hour))

	// when
	registerPhone(t, repos, "phone", logIn(t, repos, after.ID, time.Hour))

	// then
	assert.Equal(t, []model.PushInstallation{{ID: "phone", UserID: after.ID}}, phonesOf(t, repos, before.ID, after.ID))
}

func TestPushInstallation_KeepsOnePhonePerLogin(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	token := logIn(t, repos, user.ID, time.Hour)
	registerPhone(t, repos, "old-id", token)

	// when
	registerPhone(t, repos, "new-id", token)

	// then
	assert.Equal(t, []model.PushInstallation{{ID: "new-id", UserID: user.ID}}, phonesOf(t, repos, user.ID))
}

func TestPushInstallation_AcceptsAPhoneThatIsAlreadyThere(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	before, after := daotest.CreateUser(t, repos), daotest.CreateUser(t, repos)
	registerPhone(t, repos, "phone", logIn(t, repos, before.ID, time.Hour))

	// when
	err := repos.PushInstallation.Create(t.Context(), spec.NewPushInstallation{ID: "phone", SessionToken: logIn(t, repos, after.ID, time.Hour)})

	// then
	require.NoError(t, err)
	assert.Equal(t, []model.PushInstallation{{ID: "phone", UserID: after.ID}}, phonesOf(t, repos, before.ID, after.ID))
}

func TestPushInstallation_EndsWithTheLogin(t *testing.T) {
	tests := []struct {
		name  string
		lasts time.Duration
		end   func(t *testing.T, repos *repository.Repositories, userID uuid.UUID, token string)
	}{
		{
			name:  "logging out",
			lasts: time.Hour,
			end: func(t *testing.T, repos *repository.Repositories, _ uuid.UUID, token string) {
				require.NoError(t, repos.Session.Delete(t.Context(), token))
			},
		},
		{
			name:  "being signed out everywhere",
			lasts: time.Hour,
			end: func(t *testing.T, repos *repository.Repositories, userID uuid.UUID, _ string) {
				require.NoError(t, repos.Session.DeleteAllForUser(t.Context(), userID))
			},
		},
		{
			name:  "a login that ran out and is not cleaned up yet",
			lasts: -time.Minute,
			end:   func(*testing.T, *repository.Repositories, uuid.UUID, string) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			repos := daotest.NewRepos(t)
			user := daotest.CreateUser(t, repos)
			token := logIn(t, repos, user.ID, tt.lasts)
			registerPhone(t, repos, "phone", token)

			// when
			tt.end(t, repos, user.ID, token)

			// then
			assert.Empty(t, phonesOf(t, repos, user.ID))
		})
	}
}

func TestPushInstallation_ForgetsPhonesThatLostTheApp(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	registerPhone(t, repos, "gone", logIn(t, repos, user.ID, time.Hour))
	registerPhone(t, repos, "kept", logIn(t, repos, user.ID, time.Hour))

	// when
	err := repos.PushInstallation.DeleteMany(t.Context(), []string{"gone"})

	// then
	require.NoError(t, err)
	assert.Equal(t, []model.PushInstallation{{ID: "kept", UserID: user.ID}}, phonesOf(t, repos, user.ID))
}
