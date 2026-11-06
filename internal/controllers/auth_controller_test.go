package controllers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	authsvc "fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/middleware"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/siteinfo"
	usersvc "fanfiction.moe/internal/user"

	"fanfiction.moe/internal/session"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	authDeps struct {
		authSvc  *authsvc.MockService
		userSvc  *usersvc.MockService
		emailSvc *email.MockService
	}
)

func newAuthHarness(t *testing.T) (*testutil.Harness, authDeps) {
	h := testutil.NewHarness(t)
	deps := authDeps{
		authSvc:  h.AuthService,
		userSvc:  usersvc.NewMockService(t),
		emailSvc: email.NewMockService(t),
	}
	deps.emailSvc.EXPECT().Enabled(mock.Anything).Return(false).Maybe()

	h.SettingsService.EXPECT().Get(mock.Anything, mock.Anything).Return("").Maybe()
	h.SettingsService.EXPECT().GetBool(mock.Anything, mock.Anything).Return(false).Maybe()

	s := &Service{
		AuthService:      deps.authSvc,
		AuthzService:     h.AuthzService,
		UserService:      deps.userSvc,
		SessionManager:   h.SessionManager,
		TwoFactorCookies: h.TwoFactorCookies,
		TrustedDevices:   h.TrustedDevices,
		SettingsService:  h.SettingsService,
		SiteInfoService:  siteinfo.NewService(h.SettingsService, deps.emailSvc, nil),
		RateLimiter:      middleware.NewRateLimiter(cache.NewManager(engines.NewInMemory(0)), h.SettingsService),
	}
	for _, setup := range s.getAllAuthRoutes() {
		setup(h.App)
	}
	return h, deps
}

func registerRequest(remember bool) dto.RegisterRequest {
	return dto.RegisterRequest{
		Username:    "victorique",
		Password:    "graywolf1",
		Remember:    remember,
		DisplayName: "Victorique",
	}
}

func TestRegister_SignsTheNewMemberIn(t *testing.T) {
	tests := []struct {
		name       string
		remember   bool
		wantMaxAge string
	}{
		{name: "without remember me the cookie ends with the browser", remember: false},
		{name: "with remember me the cookie lasts the configured days", remember: true, wantMaxAge: "max-age=2592000"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			req := registerRequest(tc.remember)
			user := &dto.UserResponse{ID: uuid.New(), Username: "victorique", DisplayName: "Victorique"}
			deps.authSvc.EXPECT().Register(mock.Anything, req).Return(user, "session-token", nil)

			// when
			resp := h.NewRequest("POST", "/auth/register").WithJSONBody(req).DoResponse()

			// then
			require.Equal(t, http.StatusCreated, resp.StatusCode)
			cookie := resp.Header.Get("Set-Cookie")
			assert.Contains(t, cookie, testutil.SessionCookieName+"=session-token")
			assert.Contains(t, cookie, "HttpOnly")
			if tc.wantMaxAge == "" {
				assert.NotContains(t, cookie, "max-age")
				return
			}
			assert.Contains(t, cookie, tc.wantMaxAge)
		})
	}
}

func TestRegister_BadJSON(t *testing.T) {
	// given
	h, _ := newAuthHarness(t)

	// when
	status, body := h.NewRequest("POST", "/auth/register").
		WithRawBody("not json", "application/json").
		Do()

	// then
	require.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, string(body), "invalid request body")
}

func TestRegister_MissingCredentials(t *testing.T) {
	cases := []struct {
		name string
		req  dto.RegisterRequest
	}{
		{"empty username", dto.RegisterRequest{Username: "", Password: "pw"}},
		{"empty password", dto.RegisterRequest{Username: "victorique", Password: ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, _ := newAuthHarness(t)

			// when
			status, body := h.NewRequest("POST", "/auth/register").WithJSONBody(tc.req).Do()

			// then
			require.Equal(t, http.StatusBadRequest, status)
			assert.Contains(t, string(body), "username and password are required")
		})
	}
}

func TestRegister_ServiceErrors(t *testing.T) {
	cases := []struct {
		name     string
		svcErr   error
		wantCode int
		wantBody string
	}{
		{"invalid username", authsvc.ErrInvalidUsername, http.StatusBadRequest, "username must be"},
		{"reserved username", authsvc.ErrReservedUsername, http.StatusBadRequest, "reserved by the site"},
		{"registration disabled", authsvc.ErrRegistrationDisabled, http.StatusForbidden, "registration is currently disabled"},
		{"invite required", authsvc.ErrInviteRequired, http.StatusBadRequest, "invite code is required"},
		{"invalid invite", authsvc.ErrInvalidInvite, http.StatusBadRequest, "invalid or already used invite"},
		{"invalid email", authsvc.ErrInvalidEmail, http.StatusBadRequest, "a valid email address is required"},
		{"email taken", authsvc.ErrEmailTaken, http.StatusConflict, "already in use"},
		{"password too short", errors.Join(errors.New("create user"), usersvc.ErrPasswordTooShort), http.StatusBadRequest, "password must be at least 30 characters"},
		{"password too long", usersvc.ErrPasswordTooLong, http.StatusBadRequest, "password must be at most 1024 bytes"},
		{"username taken", usersvc.ErrUsernameTaken, http.StatusConflict, "username already taken"},
		{"a slur in the name", &contentfilter.RejectedError{Rejection: contentfilter.Rejection{Rule: contentfilter.RuleSlurs, Reason: "not allowed"}}, http.StatusBadRequest, "content_rejected"},
		{"internal", errors.New("boom"), http.StatusInternalServerError, "failed to register"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			req := registerRequest(false)
			deps.authSvc.EXPECT().Register(mock.Anything, req).Return(nil, "", tc.svcErr)

			// when
			status, body := h.NewRequest("POST", "/auth/register").WithJSONBody(req).Do()

			// then
			require.Equal(t, tc.wantCode, status)
			assert.Contains(t, string(body), tc.wantBody)
		})
	}
}

func TestForgotPassword_MissingUsername(t *testing.T) {
	// given
	h, _ := newAuthHarness(t)

	// when
	status, body := h.NewRequest("POST", "/auth/forgot-password").WithJSONBody(dto.ForgotPasswordRequest{Username: ""}).Do()

	// then
	require.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, string(body), "username is required")
}

func TestForgotPassword_ResponseIsIdenticalForAnyAccount(t *testing.T) {
	cases := []struct {
		name   string
		svcErr error
	}{
		{"account exists and the mail is sent", nil},
		{"username does not exist", authsvc.ErrUserNotFound},
		{"account has no email address", authsvc.ErrNoEmailAddress},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			deps.authSvc.EXPECT().ForgotPassword(mock.Anything, "alice").Return(tc.svcErr)

			// when
			status, body := h.NewRequest("POST", "/auth/forgot-password").WithJSONBody(dto.ForgotPasswordRequest{Username: "alice"}).Do()

			// then nobody can learn which usernames exist
			require.Equal(t, http.StatusOK, status)
			assert.JSONEq(t, `{"status":"ok"}`, string(body))
		})
	}
}

func TestForgotPassword_ServiceErrors(t *testing.T) {
	cases := []struct {
		name     string
		svcErr   error
		wantCode int
		wantBody string
	}{
		{"email disabled", authsvc.ErrEmailDisabled, http.StatusBadRequest, "password reset is not available"},
		{"internal", errors.New("boom"), http.StatusInternalServerError, "failed to send reset email"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			deps.authSvc.EXPECT().ForgotPassword(mock.Anything, "alice").Return(tc.svcErr)

			// when
			status, body := h.NewRequest("POST", "/auth/forgot-password").WithJSONBody(dto.ForgotPasswordRequest{Username: "alice"}).Do()

			// then
			require.Equal(t, tc.wantCode, status)
			assert.Contains(t, string(body), tc.wantBody)
		})
	}
}

func TestResetPassword_OK(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	deps.authSvc.EXPECT().ResetPassword(mock.Anything, "tok-123", "newpassword123").Return(nil)

	// when
	status, _ := h.NewRequest("POST", "/auth/reset-password").WithJSONBody(dto.ResetPasswordRequest{Token: "tok-123", NewPassword: "newpassword123"}).Do()

	// then
	require.Equal(t, http.StatusOK, status)
}

func TestResetPassword_MissingFields(t *testing.T) {
	cases := []struct {
		name string
		req  dto.ResetPasswordRequest
	}{
		{"empty token", dto.ResetPasswordRequest{Token: "", NewPassword: "newpassword123"}},
		{"empty password", dto.ResetPasswordRequest{Token: "tok", NewPassword: ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, _ := newAuthHarness(t)

			// when
			status, body := h.NewRequest("POST", "/auth/reset-password").WithJSONBody(tc.req).Do()

			// then
			require.Equal(t, http.StatusBadRequest, status)
			assert.Contains(t, string(body), "token and new password are required")
		})
	}
}

func TestResetPassword_ServiceErrors(t *testing.T) {
	cases := []struct {
		name     string
		svcErr   error
		wantCode int
		wantBody string
	}{
		{"invalid token", authsvc.ErrInvalidResetToken, http.StatusBadRequest, "reset link is invalid or has expired"},
		{"password too short", usersvc.ErrPasswordTooShort, http.StatusBadRequest, "password must be at least"},
		{"password too long", usersvc.ErrPasswordTooLong, http.StatusBadRequest, "password must be at most"},
		{"internal", errors.New("boom"), http.StatusInternalServerError, "failed to reset password"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			deps.authSvc.EXPECT().ResetPassword(mock.Anything, "tok-123", "newpassword123").Return(tc.svcErr)

			// when
			status, body := h.NewRequest("POST", "/auth/reset-password").WithJSONBody(dto.ResetPasswordRequest{Token: "tok-123", NewPassword: "newpassword123"}).Do()

			// then
			require.Equal(t, tc.wantCode, status)
			assert.Contains(t, string(body), tc.wantBody)
		})
	}
}

func TestSetEmail_OK(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	userID := uuid.New()
	h.ExpectValidSession("valid-cookie", userID)
	deps.authSvc.EXPECT().SetEmail(mock.Anything, userID, "new@example.com", "pw").Return(nil)

	// when
	status, _ := h.NewRequest("POST", "/auth/set-email").WithCookie("valid-cookie").WithJSONBody(dto.SetEmailRequest{Email: "new@example.com", Password: "pw"}).Do()

	// then
	require.Equal(t, http.StatusOK, status)
}

func TestSetEmail_RequiresASession(t *testing.T) {
	testutil.RunAuthFailureSuite(t, newAuthHarness, "POST", "/auth/set-email", dto.SetEmailRequest{Email: "new@example.com", Password: "pw"})
}

func TestSetEmail_ServiceErrors(t *testing.T) {
	cases := []struct {
		name     string
		svcErr   error
		wantCode int
		wantBody string
	}{
		{"invalid email", authsvc.ErrInvalidEmail, http.StatusBadRequest, "a valid email address is required"},
		{"the same address", authsvc.ErrEmailUnchanged, http.StatusBadRequest, "already your email address"},
		{"no mail provider", authsvc.ErrEmailChangeUnavailable, http.StatusBadRequest, "cannot send email"},
		{"wrong password", usersvc.ErrIncorrectPassword, http.StatusForbidden, "your current password is incorrect"},
		{"email taken", authsvc.ErrEmailTaken, http.StatusConflict, "already in use"},
		{"internal", errors.New("boom"), http.StatusInternalServerError, "failed to set email"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			userID := uuid.New()
			h.ExpectValidSession("valid-cookie", userID)
			deps.authSvc.EXPECT().SetEmail(mock.Anything, userID, "new@example.com", "pw").Return(tc.svcErr)

			// when
			status, body := h.NewRequest("POST", "/auth/set-email").WithCookie("valid-cookie").WithJSONBody(dto.SetEmailRequest{Email: "new@example.com", Password: "pw"}).Do()

			// then
			require.Equal(t, tc.wantCode, status)
			assert.Contains(t, string(body), tc.wantBody)
		})
	}
}

func TestVerifyEmail_OK(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	deps.authSvc.EXPECT().VerifyEmail(mock.Anything, "tok-123").Return(nil)

	// when
	status, _ := h.NewRequest("POST", "/auth/verify-email").WithJSONBody(dto.VerifyEmailRequest{Token: "tok-123"}).Do()

	// then
	require.Equal(t, http.StatusOK, status)
}

func TestVerifyEmail_MissingToken(t *testing.T) {
	// given
	h, _ := newAuthHarness(t)

	// when
	status, body := h.NewRequest("POST", "/auth/verify-email").WithJSONBody(dto.VerifyEmailRequest{Token: ""}).Do()

	// then
	require.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, string(body), "token is required")
}

func TestVerifyEmail_ServiceErrors(t *testing.T) {
	cases := []struct {
		name     string
		svcErr   error
		wantCode int
		wantBody string
	}{
		{"invalid token", authsvc.ErrInvalidVerificationToken, http.StatusBadRequest, "verification link is invalid or has expired"},
		{"the new address was taken meanwhile", authsvc.ErrEmailTaken, http.StatusConflict, "already in use"},
		{"internal", errors.New("boom"), http.StatusInternalServerError, "failed to verify email"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			deps.authSvc.EXPECT().VerifyEmail(mock.Anything, "tok-123").Return(tc.svcErr)

			// when
			status, body := h.NewRequest("POST", "/auth/verify-email").WithJSONBody(dto.VerifyEmailRequest{Token: "tok-123"}).Do()

			// then
			require.Equal(t, tc.wantCode, status)
			assert.Contains(t, string(body), tc.wantBody)
		})
	}
}

func TestResendVerification_OK(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	userID := uuid.New()
	h.ExpectValidSession("valid-cookie", userID)
	deps.authSvc.EXPECT().ResendVerification(mock.Anything, userID).Return(nil)

	// when
	status, _ := h.NewRequest("POST", "/auth/resend-verification").WithCookie("valid-cookie").Do()

	// then
	require.Equal(t, http.StatusOK, status)
}

func TestResendVerification_ServiceErrors(t *testing.T) {
	cases := []struct {
		name     string
		svcErr   error
		wantCode int
		wantBody string
	}{
		{"no email", authsvc.ErrNoEmailAddress, http.StatusBadRequest, "set an email address first"},
		{"already verified", authsvc.ErrEmailAlreadyVerified, http.StatusBadRequest, "already verified"},
		{"internal", errors.New("boom"), http.StatusInternalServerError, "failed to resend verification email"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			userID := uuid.New()
			h.ExpectValidSession("valid-cookie", userID)
			deps.authSvc.EXPECT().ResendVerification(mock.Anything, userID).Return(tc.svcErr)

			// when
			status, body := h.NewRequest("POST", "/auth/resend-verification").WithCookie("valid-cookie").Do()

			// then
			require.Equal(t, tc.wantCode, status)
			assert.Contains(t, string(body), tc.wantBody)
		})
	}
}

func TestLogin_OK(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	req := dto.LoginRequest{Username: "victorique", Password: "graywolf1", Remember: true}
	deps.authSvc.EXPECT().Login(mock.Anything, req, "").Return(&authsvc.LoginResult{User: &dto.UserResponse{ID: uuid.New(), Username: "victorique"}, SessionToken: "session-token"}, nil)

	// when
	resp := h.NewRequest("POST", "/auth/login").WithJSONBody(req).DoResponse()

	// then
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Set-Cookie"), testutil.SessionCookieName+"=session-token")
	assert.Contains(t, resp.Header.Get("Set-Cookie"), "max-age=2592000")
}

func TestLogin_AsksForTheSecondFactorWithoutStartingASession(t *testing.T) {
	// given a member with two-factor on, on a device they trusted before
	h, deps := newAuthHarness(t)
	req := dto.LoginRequest{Username: "victorique", Password: "graywolf1", Remember: true}
	deps.authSvc.EXPECT().Login(mock.Anything, req, "device-token").Return(&authsvc.LoginResult{User: &dto.UserResponse{ID: uuid.New(), Username: "victorique"}, ChallengeToken: "challenge-token"}, nil)

	// when
	resp := h.NewRequest("POST", "/auth/login").WithJSONBody(req).WithNamedCookie(testutil.TrustedDeviceCookieName, "device-token").DoResponse()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	// then only the short-lived challenge cookie is set, and nothing about the account is answered
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.JSONEq(t, `{"two_factor_required":true}`, string(raw))
	cookies := resp.Header.Values("Set-Cookie")
	require.Len(t, cookies, 1)
	assert.Contains(t, cookies[0], testutil.TwoFactorCookieName+"=challenge-token")
	assert.Contains(t, cookies[0], "max-age=300")
	assert.Contains(t, cookies[0], "HttpOnly")
}

func TestLogin_BadJSON(t *testing.T) {
	// given
	h, _ := newAuthHarness(t)

	// when
	status, body := h.NewRequest("POST", "/auth/login").
		WithRawBody("not json", "application/json").
		Do()

	// then
	require.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, string(body), "invalid request body")
}

func TestLogin_MissingCredentials(t *testing.T) {
	cases := []struct {
		name string
		req  dto.LoginRequest
	}{
		{"empty username", dto.LoginRequest{Username: "", Password: "pw"}},
		{"empty password", dto.LoginRequest{Username: "victorique", Password: ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, _ := newAuthHarness(t)

			// when
			status, body := h.NewRequest("POST", "/auth/login").WithJSONBody(tc.req).Do()

			// then
			require.Equal(t, http.StatusBadRequest, status)
			assert.Contains(t, string(body), "username and password are required")
		})
	}
}

func TestLogin_ServiceErrors(t *testing.T) {
	cases := []struct {
		name     string
		svcErr   error
		wantCode int
		wantBody string
	}{
		{"invalid credentials", usersvc.ErrInvalidCredentials, http.StatusUnauthorized, "invalid username or password"},
		{"banned", authsvc.ErrUserBanned, http.StatusForbidden, "your account has been banned"},
		{"internal", errors.New("boom"), http.StatusInternalServerError, "failed to login"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			req := dto.LoginRequest{Username: "victorique", Password: "graywolf1"}
			deps.authSvc.EXPECT().Login(mock.Anything, req, "").Return(nil, tc.svcErr)

			// when
			resp := h.NewRequest("POST", "/auth/login").WithJSONBody(req).DoResponse()
			raw, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			body := testutil.UnmarshalJSON[map[string]any](t, raw)

			// then
			require.Equal(t, tc.wantCode, resp.StatusCode)
			assert.Contains(t, body["error"], tc.wantBody)
			assert.Empty(t, resp.Header.Get("Set-Cookie"))
		})
	}
}

func TestAuthRoutes_RateLimitByIP(t *testing.T) {
	cases := []struct {
		name        string
		path        string
		body        any
		setup       func(authDeps)
		limit       *config.SiteSettingDef
		wantAllowed int
	}{
		{
			name: "login uses the credential limit",
			path: "/auth/login",
			body: dto.LoginRequest{Username: "victorique", Password: "wrong"},
			setup: func(deps authDeps) {
				deps.authSvc.EXPECT().Login(mock.Anything, mock.Anything, mock.Anything).Return(nil, usersvc.ErrInvalidCredentials)
			},
			limit:       config.SettingRateLimitCredentials,
			wantAllowed: http.StatusUnauthorized,
		},
		{
			name: "forgot password uses the email limit",
			path: "/auth/forgot-password",
			body: dto.ForgotPasswordRequest{Username: "alice"},
			setup: func(deps authDeps) {
				deps.authSvc.EXPECT().ForgotPassword(mock.Anything, "alice").Return(nil)
			},
			limit:       config.SettingRateLimitEmails,
			wantAllowed: http.StatusOK,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAuthHarness(t)
			tc.setup(deps)
			allowed := h.SettingsService.GetInt(context.Background(), tc.limit)

			// when
			allowedStatuses := make([]int, 0, allowed)
			for range allowed {
				status, _ := h.NewRequest("POST", tc.path).WithJSONBody(tc.body).Do()
				allowedStatuses = append(allowedStatuses, status)
			}
			overflowStatus, overflowBody := h.NewRequest("POST", tc.path).WithJSONBody(tc.body).Do()

			// then
			for _, status := range allowedStatuses {
				assert.Equal(t, tc.wantAllowed, status)
			}
			require.Equal(t, http.StatusTooManyRequests, overflowStatus)
			assert.Contains(t, string(overflowBody), "too many requests")
		})
	}
}

func TestLogout_RevokesTheSessionClearsTheCookieAndClosesTheSockets(t *testing.T) {
	// given
	h, _ := newAuthHarness(t)
	userID := uuid.New()
	disconnector := session.NewMockDisconnector(t)
	h.SessionManager.SetDisconnector(disconnector)
	h.ExpectValidSession("some-cookie", userID)
	h.SessionRepo.EXPECT().Delete(mock.Anything, "some-cookie").Return(nil).Once()
	disconnector.EXPECT().DisconnectUser(userID).Return(1).Once()

	// when
	resp := h.NewRequest("POST", "/auth/logout").WithCookie("some-cookie").DoResponse()

	// then
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Set-Cookie"), testutil.SessionCookieName+"=;")
	assert.Contains(t, resp.Header.Get("Set-Cookie"), "max-age=0")
}

func TestLogout_AnExpiredSessionStillClearsTheCookie(t *testing.T) {
	// given a cookie whose session is already gone, so there is no member to disconnect
	h, _ := newAuthHarness(t)
	disconnector := session.NewMockDisconnector(t)
	h.SessionManager.SetDisconnector(disconnector)
	h.ExpectInvalidSession("some-cookie")
	h.SessionRepo.EXPECT().Delete(mock.Anything, "some-cookie").Return(nil).Once()

	// when
	resp := h.NewRequest("POST", "/auth/logout").WithCookie("some-cookie").DoResponse()

	// then
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Set-Cookie"), "max-age=0")
}

func TestLogout_NoCookie(t *testing.T) {
	// given a visitor with no session, so nothing is looked up
	h, _ := newAuthHarness(t)

	// when
	status, _ := h.NewRequest("POST", "/auth/logout").Do()

	// then
	require.Equal(t, http.StatusOK, status)
}

func TestLogout_RepositoryError(t *testing.T) {
	// given
	h, _ := newAuthHarness(t)
	h.ExpectValidSession("some-cookie", uuid.New())
	h.SessionRepo.EXPECT().Delete(mock.Anything, "some-cookie").Return(errors.New("boom"))

	// when
	status, body := h.NewRequest("POST", "/auth/logout").WithCookie("some-cookie").Do()

	// then
	require.Equal(t, http.StatusInternalServerError, status)
	assert.Contains(t, string(body), "failed to logout")
}

func TestGetSession_Anonymous(t *testing.T) {
	// given
	h, _ := newAuthHarness(t)

	// when
	status, body := h.NewRequest("GET", "/auth/session").Do()

	// then
	require.Equal(t, http.StatusOK, status)
	got := testutil.UnmarshalJSON[map[string]any](t, body)
	assert.Equal(t, false, got["authenticated"])
}

func TestGetSession_OK(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	userID := uuid.New()
	h.ExpectValidSession("valid-cookie", userID)
	user := &dto.UserResponse{ID: userID, Username: "victorique", DisplayName: "Victorique", Locked: true, LockReason: "spam"}
	private := &dto.UserPrivateFields{EmailVerified: false, VerifyGraceUntil: "2026-11-02T12:00:00Z", Theme: "ink"}
	deps.userSvc.EXPECT().GetSelf(mock.Anything, userID).Return(user, private, nil)
	h.AuthzService.EXPECT().EffectivePermissions(mock.Anything, userID).Return([]authz.Permission{authz.PermWrangleCategories})

	// when
	status, body := h.NewRequest("GET", "/auth/session").WithCookie("valid-cookie").Do()

	// then the member's own state arrives with the session, so the page needs no second request
	require.Equal(t, http.StatusOK, status)
	got := testutil.UnmarshalJSON[dto.SessionResponse](t, body)
	assert.Equal(t, dto.SessionResponse{Authenticated: true, User: user, Private: private, Permissions: []string{"wrangle_categories"}}, got)
}

func TestGetSession_ADeletedAccountIsSignedOut(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	userID := uuid.New()
	h.ExpectValidSession("valid-cookie", userID)
	deps.userSvc.EXPECT().GetSelf(mock.Anything, userID).Return(nil, nil, usersvc.ErrUserNotFound)

	// when
	status, body := h.NewRequest("GET", "/auth/session").WithCookie("valid-cookie").Do()

	// then
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"authenticated":false}`, string(body))
}

func TestGetSession_AFailedLookupIsAnErrorNotASignOut(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	userID := uuid.New()
	h.ExpectValidSession("valid-cookie", userID)
	deps.userSvc.EXPECT().GetSelf(mock.Anything, userID).Return(nil, nil, errors.New("db down"))

	// when
	status, body := h.NewRequest("GET", "/auth/session").WithCookie("valid-cookie").Do()

	// then the page can retry instead of treating the member as signed out
	require.Equal(t, http.StatusInternalServerError, status)
	assert.Contains(t, string(body), "failed to load session")
}

func TestSiteInfo_OK(t *testing.T) {
	// given
	h, _ := newAuthHarness(t)

	// when
	status, body := h.NewRequest("GET", "/site-info").Do()

	// then
	require.Equal(t, http.StatusOK, status)
	got := testutil.UnmarshalJSON[dto.SiteInfoResponse](t, body)
	assert.False(t, got.MaintenanceMode)
}

func TestStaff_OK(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	deps.userSvc.EXPECT().ListStaff(mock.Anything).Return([]*dto.UserResponse{
		{ID: uuid.New(), Username: "grevil", DisplayName: "Grevil", Role: role.RoleSuperAdmin},
		{ID: uuid.New(), Username: "victorique", DisplayName: "Victorique", Role: role.RoleAdmin},
	}, nil)

	// when
	status, body := h.NewRequest("GET", "/staff").Do()

	// then
	require.Equal(t, http.StatusOK, status)
	got := testutil.UnmarshalJSON[[]dto.UserResponse](t, body)
	require.Len(t, got, 2)
	assert.Equal(t, "grevil", got[0].Username)
	assert.Equal(t, role.RoleAdmin, got[1].Role)
}

func TestStaff_ServiceError(t *testing.T) {
	// given
	h, deps := newAuthHarness(t)
	deps.userSvc.EXPECT().ListStaff(mock.Anything).Return(nil, errors.New("boom"))

	// when
	status, _ := h.NewRequest("GET", "/staff").Do()

	// then
	require.Equal(t, http.StatusInternalServerError, status)
}
