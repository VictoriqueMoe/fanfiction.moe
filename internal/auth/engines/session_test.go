package engines

import (
	"context"
	"database/sql"
	"encoding/hex"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	testDurationDays = 30
	testToken        = "3f1c9a7e2b4d6f8091a3c5e7f9b1d3e5a7c9e1f3b5d7f9a1c3e5b7d9f1a3c5e7"
	httpsBaseURL     = "https://fanfiction.test"
	httpBaseURL      = "http://localhost:4330"
)

func newTestSession(t *testing.T) (*Session, *repository.MockSessionRepository, *settings.MockService) {
	t.Helper()

	repo := repository.NewMockSessionRepository(t)
	settingsSvc := settings.NewMockService(t)

	return NewSession(repo, settingsSvc), repo, settingsSvc
}

func acquireCtx[P interface{ *E }, E any](acquire func(P) fiber.CustomCtx) fiber.CustomCtx {
	return acquire(new(E))
}

func newRequest(t *testing.T) fiber.Ctx {
	t.Helper()

	app := fiber.New()
	c := acquireCtx(app.AcquireCtx)
	t.Cleanup(func() {
		app.ReleaseCtx(c)
	})

	return c
}

func grantedCookie(t *testing.T, c fiber.Ctx, name string) *http.Cookie {
	t.Helper()

	for _, granted := range (&http.Response{Header: c.GetRespHeaders()}).Cookies() {
		if granted.Name == name {
			return granted
		}
	}

	require.Failf(t, "cookie not set", "no %s cookie was set", name)

	return nil
}

func TestSession_Token_ReadsTheLoginCookie(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		cookie  string
	}{
		{name: "https uses the host prefix", baseURL: httpsBaseURL, cookie: "__Host-ffm_session"},
		{name: "http uses the bare name", baseURL: httpBaseURL, cookie: "ffm_session"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			engine, _, settingsSvc := newTestSession(t)
			settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(tc.baseURL)
			c := newRequest(t)
			c.Request().Header.SetCookie(tc.cookie, testToken)

			// when
			got, err := engine.Token(c)

			// then
			require.NoError(t, err)
			assert.Equal(t, testToken, got)
		})
	}
}

func TestSession_Token_IgnoresACookieForTheOtherScheme(t *testing.T) {
	// given a site served over https, where only the __Host- cookie counts
	engine, _, settingsSvc := newTestSession(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpsBaseURL)
	c := newRequest(t)

	// when a bare cookie is planted, as a sibling subdomain could
	c.Request().Header.SetCookie("ffm_session", testToken)
	got, err := engine.Token(c)

	// then it is never even read
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestSession_User_AnswersTheUserTheLoginBelongsTo(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	found := &model.User{ID: uuid.New()}
	repo.EXPECT().GetUser(mock.Anything, testToken).Return(found, nil)

	// when
	got, err := engine.User(t.Context(), testToken)

	// then
	require.NoError(t, err)
	assert.Same(t, found, got)
}

func TestSession_User_ReturnsTheRepositoryError(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	repo.EXPECT().GetUser(mock.Anything, testToken).Return(nil, errDatabaseDown)

	// when
	got, err := engine.User(t.Context(), testToken)

	// then
	require.ErrorIs(t, err, errDatabaseDown)
	assert.Nil(t, got)
}

func TestSession_Grant_StoresAFreshTokenThatLastsTheConfiguredDaysWhenRemembered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// given
		engine, repo, settingsSvc := newTestSession(t)
		c := newRequest(t)
		userID := uuid.New()
		settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(testDurationDays)
		settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpsBaseURL)

		var stored spec.NewSession
		repo.EXPECT().Create(mock.Anything, mock.AnythingOfType("spec.NewSession")).RunAndReturn(func(_ context.Context, s spec.NewSession, _ ...*sql.Tx) error {
			stored = s

			return nil
		})

		// when
		err := engine.Grant(c, spec.LoginGrant{UserID: userID, Remember: true})

		// then
		require.NoError(t, err)
		raw, decodeErr := hex.DecodeString(stored.Token)
		require.NoError(t, decodeErr)
		assert.Len(t, raw, 32)
		assert.Equal(t, userID, stored.UserID)
		assert.Equal(t, time.Now().Add(testDurationDays*24*time.Hour), stored.ExpiresAt)

		granted := grantedCookie(t, c, "__Host-ffm_session")
		assert.Equal(t, stored.Token, granted.Value)
		assert.Equal(t, testDurationDays*24*60*60, granted.MaxAge)
		assert.True(t, granted.Secure)
		assert.True(t, granted.HttpOnly)
	})
}

func TestSession_Grant_FallsBackToThirtyDaysWhenTheDurationIsNotPositive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// given
		engine, repo, settingsSvc := newTestSession(t)
		settingsSvc.EXPECT().GetInt(mock.Anything, config.SettingSessionDurationDays).Return(0)
		settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpsBaseURL)

		var stored spec.NewSession
		repo.EXPECT().Create(mock.Anything, mock.AnythingOfType("spec.NewSession")).RunAndReturn(func(_ context.Context, s spec.NewSession, _ ...*sql.Tx) error {
			stored = s

			return nil
		})

		// when
		err := engine.Grant(newRequest(t), spec.LoginGrant{UserID: uuid.New(), Remember: true})

		// then
		require.NoError(t, err)
		assert.Equal(t, time.Now().Add(30*24*time.Hour), stored.ExpiresAt)
	})
}

func TestSession_Grant_LastsADayAndEndsWithTheBrowserWhenNotRemembered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// given
		engine, repo, settingsSvc := newTestSession(t)
		c := newRequest(t)
		settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpsBaseURL)

		var stored spec.NewSession
		repo.EXPECT().Create(mock.Anything, mock.AnythingOfType("spec.NewSession")).RunAndReturn(func(_ context.Context, s spec.NewSession, _ ...*sql.Tx) error {
			stored = s

			return nil
		})

		// when
		err := engine.Grant(c, spec.LoginGrant{UserID: uuid.New()})

		// then the duration setting is never read
		require.NoError(t, err)
		assert.Equal(t, time.Now().Add(transientLifetime), stored.ExpiresAt)
		assert.Zero(t, grantedCookie(t, c, "__Host-ffm_session").MaxAge)
	})
}

func TestSession_Grant_DrawsAFreshTokenEachTime(t *testing.T) {
	// given
	engine, repo, settingsSvc := newTestSession(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(httpsBaseURL)

	var tokens []string
	repo.EXPECT().Create(mock.Anything, mock.AnythingOfType("spec.NewSession")).RunAndReturn(func(_ context.Context, s spec.NewSession, _ ...*sql.Tx) error {
		tokens = append(tokens, s.Token)

		return nil
	}).Twice()

	// when
	firstErr := engine.Grant(newRequest(t), spec.LoginGrant{UserID: uuid.New()})
	secondErr := engine.Grant(newRequest(t), spec.LoginGrant{UserID: uuid.New()})

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	require.Len(t, tokens, 2)
	assert.NotEqual(t, tokens[0], tokens[1])
}

func TestSession_Grant_SetsNoCookieWhenTheSessionWasNotStored(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	c := newRequest(t)
	repo.EXPECT().Create(mock.Anything, mock.AnythingOfType("spec.NewSession")).Return(errDatabaseDown)

	// when
	err := engine.Grant(c, spec.LoginGrant{UserID: uuid.New()})

	// then
	require.ErrorIs(t, err, errDatabaseDown)
	assert.Empty(t, c.Response().Header.Peek(fiber.HeaderSetCookie))
}

func TestSession_Clear_ExpiresTheLoginCookieUnderTheSameName(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		cookie  string
	}{
		{name: "https", baseURL: httpsBaseURL, cookie: "__Host-ffm_session"},
		{name: "http", baseURL: httpBaseURL, cookie: "ffm_session"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			engine, _, settingsSvc := newTestSession(t)
			c := newRequest(t)
			settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return(tc.baseURL)

			// when
			err := engine.Clear(c)

			// then
			require.NoError(t, err)
			cleared := grantedCookie(t, c, tc.cookie)
			assert.Empty(t, cleared.Value)
			assert.Equal(t, -1, cleared.MaxAge)
		})
	}
}

func TestSession_Revoke_DeletesTheSession(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	repo.EXPECT().Delete(mock.Anything, testToken).Return(nil)

	// when
	err := engine.Revoke(t.Context(), testToken)

	// then
	require.NoError(t, err)
}

func TestSession_Revoke_DeletesNothingWithoutAToken(t *testing.T) {
	// given
	engine, _, _ := newTestSession(t)

	// when
	err := engine.Revoke(t.Context(), "")

	// then the strict repository mock sees no call
	require.NoError(t, err)
}

func TestSession_Revoke_ReturnsTheRepositoryError(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	repo.EXPECT().Delete(mock.Anything, testToken).Return(errDatabaseDown)

	// when
	err := engine.Revoke(t.Context(), testToken)

	// then
	require.ErrorIs(t, err, errDatabaseDown)
}

func TestSession_RevokeAll_DeletesEverySessionOfTheUser(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	userID := uuid.New()
	repo.EXPECT().DeleteAllForUser(mock.Anything, userID).Return(nil)

	// when
	err := engine.RevokeAll(t.Context(), userID)

	// then
	require.NoError(t, err)
}

func TestSession_RevokeOthers_KeepsTheCurrentSession(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	userID := uuid.New()
	repo.EXPECT().DeleteAllForUserExcept(mock.Anything, spec.SessionDeletionExcept{UserID: userID, KeepToken: testToken}).Return(nil)

	// when
	err := engine.RevokeOthers(t.Context(), userID, testToken)

	// then
	require.NoError(t, err)
}

func TestSession_RevokeOthers_RevokesEverySessionWithoutATokenToKeep(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	userID := uuid.New()
	repo.EXPECT().DeleteAllForUser(mock.Anything, userID).Return(nil)

	// when
	err := engine.RevokeOthers(t.Context(), userID, "")

	// then
	require.NoError(t, err)
}

func TestSession_RevokeOthers_ReturnsTheRepositoryError(t *testing.T) {
	// given
	engine, repo, _ := newTestSession(t)
	userID := uuid.New()
	repo.EXPECT().DeleteAllForUserExcept(mock.Anything, spec.SessionDeletionExcept{UserID: userID, KeepToken: testToken}).Return(errDatabaseDown)

	// when
	err := engine.RevokeOthers(t.Context(), userID, testToken)

	// then
	require.ErrorIs(t, err, errDatabaseDown)
}
