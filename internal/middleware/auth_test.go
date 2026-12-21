package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/settings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	testToken = "session-token"
)

func authRequest(t *testing.T, app *fiber.App, method, path, token string) (int, string) {
	t.Helper()

	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: testCookieName, Value: token})
	}

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, string(body)
}

func liveUser(userID uuid.UUID) *model.User {
	return &model.User{ID: userID, EmailVerified: true}
}

func TestRequireAuth(t *testing.T) {
	userID := uuid.New()
	lockedAt := "2026-11-01T10:00:00Z"
	pastGrace := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	locked := &model.User{ID: userID, EmailVerified: true, LockedAt: &lockedAt}
	unverified := &model.User{ID: userID, VerifyGraceUntil: pastGrace}
	lockedAndUnverified := &model.User{ID: userID, LockedAt: &lockedAt, VerifyGraceUntil: pastGrace}

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		user       *model.User
		authErr    error
		wantStatus int
		wantBody   string
	}{
		{name: "no session at all", method: fiber.MethodGet, path: "/api/v1/stories", wantStatus: fiber.StatusUnauthorized, wantBody: `{"error":"authentication required"}`},
		{name: "an invalid session", method: fiber.MethodGet, path: "/api/v1/stories", token: testToken, authErr: errSessionNotFound, wantStatus: fiber.StatusUnauthorized, wantBody: `{"error":"invalid or expired session"}`},
		{name: "a banned account", method: fiber.MethodGet, path: "/api/v1/stories", token: testToken, authErr: auth.ErrUserBanned, wantStatus: fiber.StatusForbidden, wantBody: `{"error":"your account has been banned"}`},
		{name: "a locked account can still read", method: fiber.MethodGet, path: "/api/v1/stories", token: testToken, user: locked, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "a locked account cannot write", method: fiber.MethodPost, path: "/api/v1/stories", token: testToken, user: locked, wantStatus: fiber.StatusForbidden, wantBody: `{"error":"your account is locked"}`},
		{name: "a locked account cannot change its email either", method: fiber.MethodPost, path: "/api/v1/auth/set-email", token: testToken, user: locked, wantStatus: fiber.StatusForbidden, wantBody: `{"error":"your account is locked"}`},
		{name: "an unverified account can still read", method: fiber.MethodGet, path: "/api/v1/stories", token: testToken, user: unverified, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "an unverified account cannot write", method: fiber.MethodDelete, path: "/api/v1/stories/abc", token: testToken, user: unverified, wantStatus: fiber.StatusForbidden, wantBody: `{"code":"email_unverified","error":"please verify your email address to continue"}`},
		{name: "an unverified account can still verify its email", method: fiber.MethodPost, path: "/api/v1/auth/verify-email", token: testToken, user: unverified, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "an unverified account can still fix its address", method: fiber.MethodPost, path: "/api/v1/auth/set-email", token: testToken, user: unverified, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "an unverified account can ask for another email", method: fiber.MethodPost, path: "/api/v1/auth/resend-verification", token: testToken, user: unverified, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "a lock is reported before a missing verification", method: fiber.MethodPost, path: "/api/v1/stories", token: testToken, user: lockedAndUnverified, wantStatus: fiber.StatusForbidden, wantBody: `{"error":"your account is locked"}`},
		{name: "a member in good standing writes", method: fiber.MethodPut, path: "/api/v1/stories/abc", token: testToken, user: liveUser(userID), wantStatus: fiber.StatusOK, wantBody: userID.String()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			authn := newTestAuthn(t)
			if tc.token != "" {
				expectAuthentication(authn, tc.token, tc.user, tc.authErr).Once()
			}

			app := fiber.New()
			app.All("/*", RequireAuth(authn), func(ctx fiber.Ctx) error {
				return ctx.SendString(signedInID(ctx).String())
			})

			// when
			status, body := authRequest(t, app, tc.method, tc.path, tc.token)

			// then
			assert.Equal(t, tc.wantStatus, status)
			if tc.wantStatus == fiber.StatusOK {
				assert.Equal(t, tc.wantBody, body)
				return
			}
			assert.JSONEq(t, tc.wantBody, body)
		})
	}
}

func TestOptionalAuth(t *testing.T) {
	userID := uuid.New()
	lockedAt := "2026-11-01T10:00:00Z"
	restricted := &model.User{ID: userID, LockedAt: &lockedAt, VerifyGraceUntil: time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)}

	tests := []struct {
		name       string
		token      string
		user       *model.User
		authErr    error
		wantUserID uuid.UUID
	}{
		{name: "a stranger browses anonymously", wantUserID: uuid.Nil},
		{name: "an invalid session browses anonymously", token: testToken, authErr: errSessionNotFound, wantUserID: uuid.Nil},
		{name: "a banned account browses anonymously", token: testToken, authErr: auth.ErrUserBanned, wantUserID: uuid.Nil},
		{name: "a locked and unverified account still reads as itself", token: testToken, user: restricted, wantUserID: userID},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			authn := newTestAuthn(t)
			if tc.token != "" {
				expectAuthentication(authn, tc.token, tc.user, tc.authErr).Once()
			}

			app := fiber.New()
			app.Post("/*", OptionalAuth(authn), func(ctx fiber.Ctx) error {
				return ctx.SendString(signedInID(ctx).String())
			})

			// when
			status, body := authRequest(t, app, fiber.MethodPost, "/api/v1/stories", tc.token)

			// then
			assert.Equal(t, fiber.StatusOK, status)
			assert.Equal(t, tc.wantUserID.String(), body)
		})
	}
}

func TestRequirePermission(t *testing.T) {
	tests := []struct {
		name       string
		granted    bool
		wantStatus int
	}{
		{name: "a granted permission passes", granted: true, wantStatus: fiber.StatusOK},
		{name: "a missing permission is refused", granted: false, wantStatus: fiber.StatusForbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			userID := uuid.New()
			authn := newTestAuthn(t)
			expectAuthentication(authn, testToken, liveUser(userID), nil).Once()
			authzSvc := authz.NewMockService(t)
			authzSvc.EXPECT().Can(mock.Anything, userID, authz.PermManageSettings).Return(tc.granted).Once()

			app := fiber.New()
			app.Get("/*", RequirePermission(authn, authzSvc, authz.PermManageSettings), func(ctx fiber.Ctx) error {
				return ctx.SendString("ok")
			})

			// when
			status, _ := authRequest(t, app, fiber.MethodGet, "/api/v1/admin/settings", testToken)

			// then
			assert.Equal(t, tc.wantStatus, status)
		})
	}
}

func TestMaintenance(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name       string
		enabled    bool
		path       string
		token      string
		canManage  bool
		wantStatus int
	}{
		{name: "an open site serves everyone", enabled: false, path: "/api/v1/stories", wantStatus: fiber.StatusOK},
		{name: "a stranger gets the maintenance answer", enabled: true, path: "/api/v1/stories", wantStatus: fiber.StatusServiceUnavailable},
		{name: "a member without settings access waits too", enabled: true, path: "/api/v1/stories", token: testToken, wantStatus: fiber.StatusServiceUnavailable},
		{name: "staff who manage settings keep working", enabled: true, path: "/api/v1/stories", token: testToken, canManage: true, wantStatus: fiber.StatusOK},
		{name: "site info still loads so the page can explain", enabled: true, path: "/api/v1/site-info", wantStatus: fiber.StatusOK},
		{name: "staff can still sign in", enabled: true, path: "/api/v1/auth/login", wantStatus: fiber.StatusOK},
		{name: "staff with two-factor can still finish signing in", enabled: true, path: "/api/v1/auth/two-factor/verify", wantStatus: fiber.StatusOK},
		{name: "the page shell still loads", enabled: true, path: "/stories", wantStatus: fiber.StatusOK},
		{name: "casing does not slip past", enabled: true, path: "/API/v1/stories", wantStatus: fiber.StatusServiceUnavailable},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			settingsSvc := settings.NewMockService(t)
			settingsSvc.EXPECT().GetBool(mock.Anything, config.SettingMaintenanceMode).Return(tc.enabled)
			authzSvc := authz.NewMockService(t)
			authn := newTestAuthn(t)
			if tc.token != "" {
				expectAuthentication(authn, tc.token, liveUser(userID), nil).Maybe()
				authzSvc.EXPECT().Can(mock.Anything, userID, authz.PermManageSettings).Return(tc.canManage).Maybe()
			}

			app := fiber.New()
			app.Use(maintenanceMiddleware(settingsSvc, authn, authzSvc))
			app.All("/*", func(ctx fiber.Ctx) error {
				return ctx.SendString("handler reached")
			})

			// when
			status, _ := authRequest(t, app, fiber.MethodGet, tc.path, tc.token)

			// then
			assert.Equal(t, tc.wantStatus, status)
		})
	}
}

func TestIsVerifyExemptPath_LetsMembersLeaveOrSecureTheirAccount(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   bool
	}{
		{fiber.MethodDelete, "/api/v1/auth/account", true},
		{fiber.MethodPut, "/api/v1/auth/password", true},
		{fiber.MethodPost, "/api/v1/auth/set-email", true},
		{fiber.MethodPost, "/api/v1/push/device", true},
		{fiber.MethodPut, "/api/v1/auth/profile", false},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			// when
			got := isVerifyExemptPath(tt.method, tt.path)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsLockExemptPath(t *testing.T) {
	// given
	roomID := uuid.New().String()

	tests := []struct {
		method string
		path   string
		want   bool
	}{
		{fiber.MethodPost, "/api/v1/notifications/read", true},
		{fiber.MethodPost, "/api/v1/notifications/7/read", true},
		{fiber.MethodPost, "/api/v1/chat/rooms/" + roomID + "/read", true},
		{fiber.MethodPost, "/api/v1/chat/rooms/" + roomID + "/messages", true},
		{fiber.MethodPost, "/api/v1/chat/dm/" + roomID + "/messages", true},
		{fiber.MethodPost, "/api/v1/push/device", true},
		{fiber.MethodDelete, "/api/v1/auth/account", true},
		{fiber.MethodPut, "/api/v1/auth/password", true},
		{fiber.MethodPost, "/api/v1/auth/account", false},
		{fiber.MethodPut, "/api/v1/auth/profile", false},
		{fiber.MethodDelete, "/api/v1/chat/rooms/" + roomID, false},
		{fiber.MethodPost, "/api/v1/fanfics", false},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			// when
			got := isLockExemptPath(tt.method, tt.path)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}
