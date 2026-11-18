package middleware

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/session"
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

var (
	errSessionNotFound = errors.New("session not found")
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

func liveState(userID uuid.UUID) model.SessionAuthState {
	return model.SessionAuthState{UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}
}

func bannedState(userID uuid.UUID) model.SessionAuthState {
	state := liveState(userID)
	state.Banned = true

	return state
}

func TestRequireAuth(t *testing.T) {
	userID := uuid.New()
	locked := liveState(userID)
	locked.Locked = true
	unverified := liveState(userID)
	unverified.RequiresEmailVerification = true
	lockedAndUnverified := locked
	lockedAndUnverified.RequiresEmailVerification = true

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		state      model.SessionAuthState
		authErr    error
		wantStatus int
		wantBody   string
	}{
		{name: "no session at all", method: fiber.MethodGet, path: "/api/v1/stories", wantStatus: fiber.StatusUnauthorized, wantBody: `{"error":"authentication required"}`},
		{name: "an invalid session", method: fiber.MethodGet, path: "/api/v1/stories", token: testToken, authErr: errSessionNotFound, wantStatus: fiber.StatusUnauthorized, wantBody: `{"error":"invalid or expired session"}`},
		{name: "a banned account", method: fiber.MethodGet, path: "/api/v1/stories", token: testToken, state: bannedState(userID), wantStatus: fiber.StatusForbidden, wantBody: `{"error":"your account has been banned"}`},
		{name: "a locked account can still read", method: fiber.MethodGet, path: "/api/v1/stories", token: testToken, state: locked, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "a locked account cannot write", method: fiber.MethodPost, path: "/api/v1/stories", token: testToken, state: locked, wantStatus: fiber.StatusForbidden, wantBody: `{"error":"your account is locked"}`},
		{name: "a locked account cannot change its email either", method: fiber.MethodPost, path: "/api/v1/auth/set-email", token: testToken, state: locked, wantStatus: fiber.StatusForbidden, wantBody: `{"error":"your account is locked"}`},
		{name: "an unverified account can still read", method: fiber.MethodGet, path: "/api/v1/stories", token: testToken, state: unverified, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "an unverified account cannot write", method: fiber.MethodDelete, path: "/api/v1/stories/abc", token: testToken, state: unverified, wantStatus: fiber.StatusForbidden, wantBody: `{"code":"email_unverified","error":"please verify your email address to continue"}`},
		{name: "an unverified account can still verify its email", method: fiber.MethodPost, path: "/api/v1/auth/verify-email", token: testToken, state: unverified, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "an unverified account can still fix its address", method: fiber.MethodPost, path: "/api/v1/auth/set-email", token: testToken, state: unverified, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "an unverified account can ask for another email", method: fiber.MethodPost, path: "/api/v1/auth/resend-verification", token: testToken, state: unverified, wantStatus: fiber.StatusOK, wantBody: userID.String()},
		{name: "a lock is reported before a missing verification", method: fiber.MethodPost, path: "/api/v1/stories", token: testToken, state: lockedAndUnverified, wantStatus: fiber.StatusForbidden, wantBody: `{"error":"your account is locked"}`},
		{name: "a member in good standing writes", method: fiber.MethodPut, path: "/api/v1/stories/abc", token: testToken, state: liveState(userID), wantStatus: fiber.StatusOK, wantBody: userID.String()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			sessions, repo := newTestSessions(t, settings.NewMockService(t))
			if tc.token != "" {
				repo.EXPECT().GetAuthState(mock.Anything, tc.token).Return(tc.state, tc.authErr).Once()
			}
			if tc.state.Banned {
				repo.EXPECT().Delete(mock.Anything, tc.token).Return(nil).Once()
			}

			app := fiber.New()
			app.All("/*", RequireAuth(sessions), func(ctx fiber.Ctx) error {
				userID, _ := ctx.Locals("userID").(uuid.UUID)

				return ctx.SendString(userID.String())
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

func TestRequireAuth_IgnoresASessionCookieForTheOtherScheme(t *testing.T) {
	// given a site served over https, where only the __Host- cookie counts
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.test")
	sessions := session.NewManager(nil, nil, nil, settingsSvc)

	app := fiber.New()
	app.Get("/*", RequireAuth(sessions), func(ctx fiber.Ctx) error {
		return ctx.SendString("handler reached")
	})

	// when a bare cookie is planted, as a sibling subdomain could
	status, _ := authRequest(t, app, fiber.MethodGet, "/api/v1/stories", testToken)

	// then it is never even looked up
	assert.Equal(t, fiber.StatusUnauthorized, status)
}

func TestOptionalAuth(t *testing.T) {
	userID := uuid.New()
	restricted := liveState(userID)
	restricted.Locked = true
	restricted.RequiresEmailVerification = true

	tests := []struct {
		name       string
		token      string
		state      model.SessionAuthState
		authErr    error
		wantUserID uuid.UUID
	}{
		{name: "a stranger browses anonymously", wantUserID: uuid.Nil},
		{name: "an invalid session browses anonymously", token: testToken, authErr: errSessionNotFound, wantUserID: uuid.Nil},
		{name: "a banned account browses anonymously", token: testToken, state: bannedState(userID), wantUserID: uuid.Nil},
		{name: "a locked and unverified account still reads as itself", token: testToken, state: restricted, wantUserID: userID},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			sessions, repo := newTestSessions(t, settings.NewMockService(t))
			if tc.token != "" {
				repo.EXPECT().GetAuthState(mock.Anything, tc.token).Return(tc.state, tc.authErr).Once()
			}
			if tc.state.Banned {
				repo.EXPECT().Delete(mock.Anything, tc.token).Return(nil).Once()
			}

			app := fiber.New()
			app.Post("/*", OptionalAuth(sessions), func(ctx fiber.Ctx) error {
				userID, _ := ctx.Locals("userID").(uuid.UUID)

				return ctx.SendString(userID.String())
			})

			// when
			status, body := authRequest(t, app, fiber.MethodPost, "/api/v1/stories", tc.token)

			// then
			assert.Equal(t, fiber.StatusOK, status)
			assert.Equal(t, tc.wantUserID.String(), body)
		})
	}
}

func TestVisitorLanguages_KeepsEachCodeOnce(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   []string
	}{
		{name: "no header", header: "", want: []string{}},
		{name: "a list with spaces, gaps and repeats", header: " en, de ,en,,", want: []string{"en", "de"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got := visitorLanguages(tc.header)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOptionalAuth_ReadsAMembersLanguagesFromTheirAccountAndAVisitorsFromTheBrowser(t *testing.T) {
	userID := uuid.New()
	member := liveState(userID)
	member.HideMature = true
	member.StoryLanguages = []string{"en"}

	tests := []struct {
		name  string
		token string
		want  spec.Reader
	}{
		{name: "a member", token: testToken, want: spec.Reader{ID: userID, HidesMature: true, Languages: []string{"en"}}},
		{name: "a visitor", want: spec.Reader{Languages: []string{"de", "ja"}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			sessions, repo := newTestSessions(t, settings.NewMockService(t))
			if tc.token != "" {
				repo.EXPECT().GetAuthState(mock.Anything, tc.token).Return(member, nil).Once()
			}

			var got spec.Reader
			app := fiber.New()
			app.Get("/*", OptionalAuth(sessions), func(ctx fiber.Ctx) error {
				got, _ = ctx.Locals("reader").(spec.Reader)

				return ctx.SendStatus(fiber.StatusOK)
			})

			req := httptest.NewRequest(fiber.MethodGet, "/api/v1/fanfics", nil)
			req.Header.Set(languagesHeader, "de, ja")
			if tc.token != "" {
				req.AddCookie(&http.Cookie{Name: testCookieName, Value: tc.token})
			}

			// when
			resp, err := app.Test(req)

			// then
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			assert.Equal(t, tc.want, got)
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
			sessions, repo := newTestSessions(t, settings.NewMockService(t))
			repo.EXPECT().GetAuthState(mock.Anything, testToken).Return(liveState(userID), nil).Once()
			authzSvc := authz.NewMockService(t)
			authzSvc.EXPECT().Can(mock.Anything, userID, authz.PermManageSettings).Return(tc.granted).Once()

			app := fiber.New()
			app.Get("/*", RequirePermission(sessions, authzSvc, authz.PermManageSettings), func(ctx fiber.Ctx) error {
				return ctx.SendString("ok")
			})

			// when
			status, _ := authRequest(t, app, fiber.MethodGet, "/api/v1/admin/settings", testToken)

			// then
			assert.Equal(t, tc.wantStatus, status)
		})
	}
}

func TestAuthenticate_TheMaintenanceGateAndTheRouteShareOneLookup(t *testing.T) {
	// given maintenance mode and a member who manages settings
	userID := uuid.New()
	authzSvc := authz.NewMockService(t)
	authzSvc.EXPECT().Can(mock.Anything, userID, authz.PermManageSettings).Return(true).Once()
	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().GetBool(mock.Anything, config.SettingMaintenanceMode).Return(true).Once()
	sessions, repo := newTestSessions(t, settingsSvc)
	repo.EXPECT().GetAuthState(mock.Anything, testToken).Return(liveState(userID), nil).Once()

	app := fiber.New()
	app.Use(maintenanceMiddleware(settingsSvc, sessions, authzSvc))
	app.Get("/api/v1/stories", RequireAuth(sessions), func(ctx fiber.Ctx) error {
		id, _ := ctx.Locals("userID").(uuid.UUID)

		return ctx.SendString(id.String())
	})

	// when
	status, body := authRequest(t, app, fiber.MethodGet, "/api/v1/stories", testToken)

	// then
	assert.Equal(t, fiber.StatusOK, status)
	assert.Equal(t, userID.String(), body)
}

func TestAuthenticate_ARefusedSessionIsNotLookedUpAgain(t *testing.T) {
	// given two auth middlewares on one route
	sessions, repo := newTestSessions(t, settings.NewMockService(t))
	repo.EXPECT().GetAuthState(mock.Anything, testToken).Return(model.SessionAuthState{}, errSessionNotFound).Once()

	app := fiber.New()
	app.Get("/api/v1/stories", OptionalAuth(sessions), RequireAuth(sessions), func(ctx fiber.Ctx) error {
		return ctx.SendString("handler reached")
	})

	// when
	status, _ := authRequest(t, app, fiber.MethodGet, "/api/v1/stories", testToken)

	// then the second middleware reuses the first answer
	assert.Equal(t, fiber.StatusUnauthorized, status)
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
			sessions, repo := newTestSessions(t, settingsSvc)
			if tc.token != "" {
				repo.EXPECT().GetAuthState(mock.Anything, tc.token).Return(liveState(userID), nil).Maybe()
				authzSvc.EXPECT().Can(mock.Anything, userID, authz.PermManageSettings).Return(tc.canManage).Maybe()
			}

			app := fiber.New()
			app.Use(maintenanceMiddleware(settingsSvc, sessions, authzSvc))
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
