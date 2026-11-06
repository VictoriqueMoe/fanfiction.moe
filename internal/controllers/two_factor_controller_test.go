package controllers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"

	authsvc "fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/twofactor"
	usersvc "fanfiction.moe/internal/user"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	twoFactorDeps struct {
		twoFactor *twofactor.MockService
		users     *usersvc.MockService
	}

	recorded struct {
		status  int
		body    string
		cookies []*http.Cookie
	}
)

const (
	twoFactorPath             = "/auth/two-factor"
	twoFactorEnrolmentPath    = "/auth/two-factor/enrolment"
	twoFactorConfirmationPath = "/auth/two-factor/confirmation"
	twoFactorVerifyPath       = "/auth/two-factor/verify"
	twoFactorChallengeToken   = "9c1e3b5d7f9a1c3e5b7d9f1a3c5e7b9d1f3a5c7e9b1d3f5a7c9e1b3d5f7a9c1e"
	twoFactorSessionToken     = "1a3c5e7b9d1f3a5c7e9b1d3f5a7c9e1b3d5f7a9c1e3b5d7f9a1c3e5b7d9f1a3c"
	twoFactorDeviceToken      = "3c5e7b9d1f3a5c7e9b1d3f5a7c9e1b3d5f7a9c1e3b5d7f9a1c3e5b7d9f1a3c5e"
	twoFactorPassword         = "correct horse battery"
	twoFactorCode             = "081804"
	twoFactorSecret           = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	twoFactorURI              = "otpauth://totp/fanfiction.moe:victorique?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=fanfiction.moe&algorithm=SHA1&digits=6&period=30"
	twoFactorSessionCookie    = "valid-cookie"
	testClientIPHeader        = "X-Test-Client-IP"
)

var (
	twoFactorRecoveryCodes = []string{"abcde-fgh23", "jkmnp-qrs45"}

	errTwoFactorStoreDown = errors.New("store down")
)

func newTwoFactorHarness(t *testing.T) (*testutil.Harness, twoFactorDeps) {
	t.Helper()

	h := testutil.NewHarness(t)
	deps := twoFactorDeps{twoFactor: twofactor.NewMockService(t), users: usersvc.NewMockService(t)}

	h.App.Use(func(ctx fiber.Ctx) error {
		if ip := ctx.Get(testClientIPHeader); ip != "" {
			ctx.SetLocal("client_ip", ip)
		}

		return ctx.Next()
	})

	s := &Service{
		AuthService:      h.AuthService,
		AuthzService:     h.AuthzService,
		UserService:      deps.users,
		TwoFactorService: deps.twoFactor,
		SessionManager:   h.SessionManager,
		TwoFactorCookies: h.TwoFactorCookies,
		TrustedDevices:   h.TrustedDevices,
		SettingsService:  h.SettingsService,
		RateLimiter:      middleware.NewRateLimiter(cache.NewManager(engines.NewInMemory(0)), h.SettingsService),
	}
	for _, setup := range s.getAllTwoFactorRoutes() {
		setup(h.App)
	}

	return h, deps
}

func signedIn(h *testutil.Harness) uuid.UUID {
	userID := uuid.New()
	h.ExpectValidSession(twoFactorSessionCookie, userID)

	return userID
}

func expectTwoFactorAccount(deps twoFactorDeps, userID uuid.UUID) {
	deps.users.EXPECT().GetByID(mock.Anything, userID).Return(&dto.UserResponse{ID: userID, Username: "Victorique", DisplayName: "Victorique"}, nil)
}

func ownsChallenge(deps twoFactorDeps, userID uuid.UUID) {
	deps.twoFactor.EXPECT().ChallengeOwner(mock.Anything, twoFactorChallengeToken).Return(userID, nil)
	expectTwoFactorAccount(deps, userID)
}

func record(t *testing.T, req *testutil.Request) recorded {
	t.Helper()

	resp := req.DoResponse()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return recorded{status: resp.StatusCode, body: string(raw), cookies: resp.Cookies()}
}

func (r recorded) cookie(t *testing.T, name string) *http.Cookie {
	t.Helper()

	for _, candidate := range r.cookies {
		if candidate.Name == name {
			return candidate
		}
	}

	require.Failf(t, "cookie not set", "no %s cookie in the response", name)

	return nil
}

func (r recorded) sets(name string) bool {
	for _, candidate := range r.cookies {
		if candidate.Name == name {
			return true
		}
	}

	return false
}

func assertTwoFactorCookieCleared(t *testing.T, got recorded) {
	t.Helper()

	cleared := got.cookie(t, testutil.TwoFactorCookieName)
	assert.Empty(t, cleared.Value)
	assert.Equal(t, -1, cleared.MaxAge)
	assert.Equal(t, "/", cleared.Path)
	assert.True(t, cleared.HttpOnly)
}

func TestTwoFactorController_AccountRoutesRunTheAuthFailureSuite(t *testing.T) {
	routes := []struct {
		method string
		path   string
		body   any
	}{
		{method: http.MethodGet, path: twoFactorPath},
		{method: http.MethodPost, path: twoFactorEnrolmentPath, body: dto.TwoFactorEnrolmentRequest{CurrentPassword: twoFactorPassword}},
		{method: http.MethodPost, path: twoFactorConfirmationPath, body: dto.TwoFactorCodeRequest{Code: twoFactorCode}},
		{method: http.MethodDelete, path: twoFactorPath, body: dto.TwoFactorCodeRequest{Code: twoFactorCode}},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			testutil.RunAuthFailureSuite(t, newTwoFactorHarness, route.method, route.path, route.body)
		})
	}
}

func TestTwoFactorController_StatusAnswersWhetherTwoFactorIsOn(t *testing.T) {
	// given
	h, deps := newTwoFactorHarness(t)
	userID := signedIn(h)
	deps.twoFactor.EXPECT().Status(mock.Anything, userID).Return(&dto.TwoFactorStatusResponse{Enabled: true}, nil)

	// when
	got := record(t, h.NewRequest(http.MethodGet, twoFactorPath).WithCookie(twoFactorSessionCookie))

	// then
	assert.Equal(t, http.StatusOK, got.status)
	assert.JSONEq(t, `{"enabled":true}`, got.body)
}

func TestTwoFactorController_EnrolmentNeedsTheCurrentPassword(t *testing.T) {
	// given
	h, deps := newTwoFactorHarness(t)
	expectTwoFactorAccount(deps, signedIn(h))

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorEnrolmentPath).WithJSONBody(dto.TwoFactorEnrolmentRequest{}).WithCookie(twoFactorSessionCookie))

	// then the strict mocks see no enrolment
	assert.Equal(t, http.StatusBadRequest, got.status)
	assert.JSONEq(t, `{"error":"current password is required"}`, got.body)
}

func TestTwoFactorController_EnrolmentAnswersTheSecretAndItsURI(t *testing.T) {
	// given
	h, deps := newTwoFactorHarness(t)
	userID := signedIn(h)
	expectTwoFactorAccount(deps, userID)
	deps.twoFactor.EXPECT().BeginEnrolment(mock.Anything, spec.TwoFactorEnrolmentStart{UserID: userID, CurrentPassword: twoFactorPassword}).Return(&dto.TwoFactorEnrolmentResponse{Secret: twoFactorSecret, URI: twoFactorURI}, nil)

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorEnrolmentPath).WithJSONBody(dto.TwoFactorEnrolmentRequest{CurrentPassword: twoFactorPassword}).WithCookie(twoFactorSessionCookie))

	// then
	assert.Equal(t, http.StatusCreated, got.status)
	assert.JSONEq(t, `{"secret":"`+twoFactorSecret+`","otpauth_uri":"`+twoFactorURI+`"}`, got.body)
}

func TestTwoFactorController_EnrolmentMapsTheRefusals(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		want   string
	}{
		{name: "the wrong password", err: usersvc.ErrIncorrectPassword, status: http.StatusForbidden, want: `{"error":"your current password is incorrect","code":"incorrect_password"}`},
		{name: "two-factor already on", err: fmt.Errorf("begin: %w", twofactor.ErrAlreadyEnabled), status: http.StatusConflict, want: `{"error":"two-factor authentication is already on","code":"two_factor_enabled"}`},
		{name: "a store failure", err: errTwoFactorStoreDown, status: http.StatusInternalServerError, want: `{"error":"failed to start setting up two-factor authentication"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newTwoFactorHarness(t)
			userID := signedIn(h)
			expectTwoFactorAccount(deps, userID)
			deps.twoFactor.EXPECT().BeginEnrolment(mock.Anything, mock.Anything).Return(nil, tc.err)

			// when
			got := record(t, h.NewRequest(http.MethodPost, twoFactorEnrolmentPath).WithJSONBody(dto.TwoFactorEnrolmentRequest{CurrentPassword: twoFactorPassword}).WithCookie(twoFactorSessionCookie))

			// then
			assert.Equal(t, tc.status, got.status)
			assert.JSONEq(t, tc.want, got.body)
		})
	}
}

func TestTwoFactorController_ConfirmationAnswersTheRecoveryCodesOnce(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "audited", err: nil},
		{name: "turned on but not audited", err: fmt.Errorf("%w: %w", twofactor.ErrNotAudited, errTwoFactorStoreDown)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newTwoFactorHarness(t)
			userID := signedIn(h)
			expectTwoFactorAccount(deps, userID)
			confirmation := spec.TwoFactorConfirmation{UserID: userID, Code: twoFactorCode, KeepToken: twoFactorSessionCookie}
			deps.twoFactor.EXPECT().ConfirmEnrolment(mock.Anything, confirmation).Return(&dto.TwoFactorRecoveryCodesResponse{RecoveryCodes: twoFactorRecoveryCodes}, tc.err)

			// when
			got := record(t, h.NewRequest(http.MethodPost, twoFactorConfirmationPath).WithJSONBody(dto.TwoFactorCodeRequest{Code: twoFactorCode}).WithCookie(twoFactorSessionCookie))

			// then the session that turned it on is the one kept, and the codes are never lost
			assert.Equal(t, http.StatusOK, got.status)
			assert.JSONEq(t, `{"recovery_codes":["abcde-fgh23","jkmnp-qrs45"]}`, got.body)
		})
	}
}

func TestTwoFactorController_CodeEntriesAreLimitedPerAccount(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		given  func(deps twoFactorDeps)
	}{
		{
			name:   "confirming",
			method: http.MethodPost,
			path:   twoFactorConfirmationPath,
			given: func(deps twoFactorDeps) {
				deps.twoFactor.EXPECT().ConfirmEnrolment(mock.Anything, mock.Anything).Return(nil, twofactor.ErrInvalidCode)
			},
		},
		{
			name:   "turning off",
			method: http.MethodDelete,
			path:   twoFactorPath,
			given: func(deps twoFactorDeps) {
				deps.twoFactor.EXPECT().Disable(mock.Anything, mock.Anything).Return(twofactor.ErrInvalidCode)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given one session guessing codes from many addresses
			h, deps := newTwoFactorHarness(t)
			userID := signedIn(h)
			deps.users.EXPECT().GetByID(mock.Anything, userID).Return(&dto.UserResponse{ID: userID, Username: "Victorique"}, nil)
			tc.given(deps)

			for i := range h.SettingsService.GetInt(context.Background(), config.SettingRateLimitCredentials) {
				got := record(t, h.NewRequest(tc.method, tc.path).WithJSONBody(dto.TwoFactorCodeRequest{Code: "123456"}).WithCookie(twoFactorSessionCookie).WithHeader(testClientIPHeader, fmt.Sprintf("198.51.100.%d", i+1)))
				require.Equal(t, http.StatusBadRequest, got.status)
			}

			// when
			got := record(t, h.NewRequest(tc.method, tc.path).WithJSONBody(dto.TwoFactorCodeRequest{Code: "123456"}).WithCookie(twoFactorSessionCookie).WithHeader(testClientIPHeader, "203.0.113.9"))

			// then
			assert.Equal(t, http.StatusTooManyRequests, got.status)
		})
	}
}

func TestTwoFactorController_ConfirmationMapsTheRefusals(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		want   string
	}{
		{name: "the wrong code", err: twofactor.ErrInvalidCode, status: http.StatusBadRequest, want: `{"error":"that code is not right","code":"invalid_code"}`},
		{name: "no enrolment started", err: twofactor.ErrNotEnrolling, status: http.StatusConflict, want: `{"error":"start setting up two-factor authentication first","code":"two_factor_not_started"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newTwoFactorHarness(t)
			userID := signedIn(h)
			expectTwoFactorAccount(deps, userID)
			deps.twoFactor.EXPECT().ConfirmEnrolment(mock.Anything, mock.Anything).Return(nil, tc.err)

			// when
			got := record(t, h.NewRequest(http.MethodPost, twoFactorConfirmationPath).WithJSONBody(dto.TwoFactorCodeRequest{Code: twoFactorCode}).WithCookie(twoFactorSessionCookie))

			// then
			assert.Equal(t, tc.status, got.status)
			assert.JSONEq(t, tc.want, got.body)
		})
	}
}

func TestTwoFactorController_DisableAnswersNoContent(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "audited", err: nil},
		{name: "turned off but not audited", err: fmt.Errorf("%w: %w", twofactor.ErrNotAudited, errTwoFactorStoreDown)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newTwoFactorHarness(t)
			userID := signedIn(h)
			expectTwoFactorAccount(deps, userID)
			deps.twoFactor.EXPECT().Disable(mock.Anything, spec.TwoFactorCodeEntry{UserID: userID, Code: twoFactorCode}).Return(tc.err)

			// when
			got := record(t, h.NewRequest(http.MethodDelete, twoFactorPath).WithJSONBody(dto.TwoFactorCodeRequest{Code: twoFactorCode}).WithCookie(twoFactorSessionCookie))

			// then
			assert.Equal(t, http.StatusNoContent, got.status)
		})
	}
}

func TestTwoFactorController_DisableMapsTheRefusals(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		want   string
	}{
		{name: "the wrong code", err: twofactor.ErrInvalidCode, status: http.StatusBadRequest, want: `{"error":"that code is not right","code":"invalid_code"}`},
		{name: "two-factor not on", err: twofactor.ErrNotEnabled, status: http.StatusNotFound, want: `{"error":"two-factor authentication is not on","code":"two_factor_not_enabled"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newTwoFactorHarness(t)
			userID := signedIn(h)
			expectTwoFactorAccount(deps, userID)
			deps.twoFactor.EXPECT().Disable(mock.Anything, mock.Anything).Return(tc.err)

			// when
			got := record(t, h.NewRequest(http.MethodDelete, twoFactorPath).WithJSONBody(dto.TwoFactorCodeRequest{Code: twoFactorCode}).WithCookie(twoFactorSessionCookie))

			// then
			assert.Equal(t, tc.status, got.status)
			assert.JSONEq(t, tc.want, got.body)
		})
	}
}

func TestTwoFactorController_VerifyWithoutTheChallengeCookieAnswersExpired(t *testing.T) {
	// given
	h, _ := newTwoFactorHarness(t)

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: twoFactorCode}))

	// then the strict mocks see no verification
	assert.Equal(t, http.StatusUnauthorized, got.status)
	assert.JSONEq(t, `{"error":"signing in took too long, sign in again","code":"two_factor_expired"}`, got.body)
	assertTwoFactorCookieCleared(t, got)
	assert.False(t, got.sets(testutil.SessionCookieName))
}

func TestTwoFactorController_VerifyOfAnExpiredChallengeClearsTheCookie(t *testing.T) {
	// given a challenge that is gone before its owner can be found, so the strict mocks see no code checked
	h, deps := newTwoFactorHarness(t)
	deps.twoFactor.EXPECT().ChallengeOwner(mock.Anything, twoFactorChallengeToken).Return(uuid.Nil, fmt.Errorf("read: %w", twofactor.ErrChallengeExpired))

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: twoFactorCode}).WithNamedCookie(testutil.TwoFactorCookieName, twoFactorChallengeToken))

	// then
	assert.Equal(t, http.StatusUnauthorized, got.status)
	assert.JSONEq(t, `{"error":"signing in took too long, sign in again","code":"two_factor_expired"}`, got.body)
	assertTwoFactorCookieCleared(t, got)
	assert.False(t, got.sets(testutil.SessionCookieName))
}

func TestTwoFactorController_VerifyOfAChallengeThatExpiresWhileTheCodeIsCheckedClearsTheCookie(t *testing.T) {
	// given
	h, deps := newTwoFactorHarness(t)
	ownsChallenge(deps, uuid.New())
	h.AuthService.EXPECT().CompleteTwoFactor(mock.Anything, spec.TwoFactorVerification{ChallengeToken: twoFactorChallengeToken, Code: twoFactorCode}).Return(nil, fmt.Errorf("attempt: %w", twofactor.ErrChallengeExpired))

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: twoFactorCode}).WithNamedCookie(testutil.TwoFactorCookieName, twoFactorChallengeToken))

	// then
	assert.Equal(t, http.StatusUnauthorized, got.status)
	assertTwoFactorCookieCleared(t, got)
	assert.False(t, got.sets(testutil.SessionCookieName))
}

func TestTwoFactorController_VerifyGuessesAreLimitedPerAccountAcrossSignIns(t *testing.T) {
	// given one account's codes guessed from many addresses
	h, deps := newTwoFactorHarness(t)
	ownsChallenge(deps, uuid.New())
	h.AuthService.EXPECT().CompleteTwoFactor(mock.Anything, mock.Anything).Return(nil, twofactor.ErrInvalidCode)
	for i := range h.SettingsService.GetInt(context.Background(), config.SettingRateLimitCredentials) {
		got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: "123456"}).WithNamedCookie(testutil.TwoFactorCookieName, twoFactorChallengeToken).WithHeader(testClientIPHeader, fmt.Sprintf("198.51.100.%d", i+1)))
		require.Equal(t, http.StatusBadRequest, got.status)
	}

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: "123456"}).WithNamedCookie(testutil.TwoFactorCookieName, twoFactorChallengeToken).WithHeader(testClientIPHeader, "203.0.113.9"))

	// then the account's own bucket refuses before the code is checked again
	assert.Equal(t, http.StatusTooManyRequests, got.status)
}

func TestTwoFactorController_VerifyOfAWrongCodeKeepsTheChallenge(t *testing.T) {
	// given
	h, deps := newTwoFactorHarness(t)
	ownsChallenge(deps, uuid.New())
	h.AuthService.EXPECT().CompleteTwoFactor(mock.Anything, mock.Anything).Return(nil, twofactor.ErrInvalidCode)

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: "123456"}).WithNamedCookie(testutil.TwoFactorCookieName, twoFactorChallengeToken))

	// then the browser keeps its cookie for the next try
	assert.Equal(t, http.StatusBadRequest, got.status)
	assert.JSONEq(t, `{"error":"that code is not right","code":"invalid_code"}`, got.body)
	assert.Empty(t, got.cookies)
}

func TestTwoFactorController_VerifyRefusesABannedAccount(t *testing.T) {
	// given
	h, deps := newTwoFactorHarness(t)
	ownsChallenge(deps, uuid.New())
	h.AuthService.EXPECT().CompleteTwoFactor(mock.Anything, mock.Anything).Return(nil, authsvc.ErrUserBanned)

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: twoFactorCode}).WithNamedCookie(testutil.TwoFactorCookieName, twoFactorChallengeToken))

	// then
	assert.Equal(t, http.StatusForbidden, got.status)
	assert.JSONEq(t, `{"error":"your account has been banned"}`, got.body)
	assert.False(t, got.sets(testutil.SessionCookieName))
}

func TestTwoFactorController_VerifySignsInAndClearsTheChallengeCookie(t *testing.T) {
	// given
	h, deps := newTwoFactorHarness(t)
	userID := uuid.New()
	account := &dto.UserResponse{ID: userID, Username: "Victorique", DisplayName: "Victorique"}
	verification := spec.TwoFactorVerification{ChallengeToken: twoFactorChallengeToken, Code: twoFactorCode, TrustDevice: true}
	ownsChallenge(deps, userID)
	h.AuthService.EXPECT().CompleteTwoFactor(mock.Anything, verification).Return(&authsvc.TwoFactorSignIn{User: account, SessionToken: twoFactorSessionToken, Remember: true, TrustedDeviceToken: twoFactorDeviceToken}, nil)

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: twoFactorCode, TrustDevice: true}).WithNamedCookie(testutil.TwoFactorCookieName, twoFactorChallengeToken))

	// then
	require.Equal(t, http.StatusOK, got.status)
	assert.Equal(t, *account, testutil.UnmarshalJSON[dto.UserResponse](t, []byte(got.body)))
	assertTwoFactorCookieCleared(t, got)
	session := got.cookie(t, testutil.SessionCookieName)
	assert.Equal(t, twoFactorSessionToken, session.Value)
	assert.True(t, session.HttpOnly)
	assert.Equal(t, 30*24*60*60, session.MaxAge)
	trusted := got.cookie(t, testutil.TrustedDeviceCookieName)
	assert.Equal(t, twoFactorDeviceToken, trusted.Value)
	assert.Equal(t, int(twofactor.TrustedDeviceTTL.Seconds()), trusted.MaxAge)
	assert.True(t, trusted.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, trusted.SameSite)
}

func TestTwoFactorController_VerifyWithoutRememberMeOrTrustSetsOnlyABrowserSession(t *testing.T) {
	// given
	h, deps := newTwoFactorHarness(t)
	userID := uuid.New()
	ownsChallenge(deps, userID)
	h.AuthService.EXPECT().CompleteTwoFactor(mock.Anything, spec.TwoFactorVerification{ChallengeToken: twoFactorChallengeToken, Code: twoFactorCode}).Return(&authsvc.TwoFactorSignIn{User: &dto.UserResponse{ID: userID}, SessionToken: twoFactorSessionToken}, nil)

	// when
	got := record(t, h.NewRequest(http.MethodPost, twoFactorVerifyPath).WithJSONBody(dto.TwoFactorVerifyRequest{Code: twoFactorCode}).WithNamedCookie(testutil.TwoFactorCookieName, twoFactorChallengeToken))

	// then
	require.Equal(t, http.StatusOK, got.status)
	session := got.cookie(t, testutil.SessionCookieName)
	assert.Equal(t, twoFactorSessionToken, session.Value)
	assert.Zero(t, session.MaxAge)
	assert.False(t, got.sets(testutil.TrustedDeviceCookieName))
}
