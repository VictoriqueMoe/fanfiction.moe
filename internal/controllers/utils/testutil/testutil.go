package testutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authsvc "fanfiction.moe/internal/auth"
	authzsvc "fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/cookie"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/session"
	settingssvc "fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/twofactor"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	Harness struct {
		T                *testing.T
		App              *fiber.App
		SessionManager   *session.Manager
		TwoFactorCookies *cookie.Builder
		TrustedDevices   *cookie.Builder
		SessionRepo      *repository.MockSessionRepository
		UserRepo         *repository.MockUserRepository
		SettingsService  *settingssvc.MockService
		AuthService      *authsvc.MockService
		AuthzService     *authzsvc.MockService
	}

	Request struct {
		h       *Harness
		method  string
		path    string
		body    io.Reader
		cookie  string
		cookies []*http.Cookie
		headers map[string]string
	}

	authCase struct {
		name     string
		cookie   string
		setup    func(*Harness)
		wantCode int
		wantBody string
	}
)

const (
	testRequestTimeout      = 30 * time.Second
	SessionCookieName       = "ffm_session"
	SessionUsername         = "Victorique"
	TwoFactorCookieName     = twofactor.ChallengeCookieName
	TrustedDeviceCookieName = twofactor.TrustedDeviceCookieName
)

func baseAuthFailureCases() []authCase {
	return []authCase{
		{
			name:     "no cookie",
			cookie:   "",
			setup:    func(_ *Harness) {},
			wantCode: http.StatusUnauthorized,
			wantBody: "authentication required",
		},
		{
			name:     "invalid session",
			cookie:   "bogus",
			setup:    func(h *Harness) { h.ExpectInvalidSession("bogus") },
			wantCode: http.StatusUnauthorized,
			wantBody: "invalid or expired session",
		},
		{
			name:     "banned",
			cookie:   "banned-cookie",
			setup:    func(h *Harness) { h.ExpectBannedUser("banned-cookie") },
			wantCode: http.StatusForbidden,
			wantBody: "banned",
		},
	}
}

func runAuthCases[H any](t *testing.T, factory func(t *testing.T) (*Harness, H), method, path string, body any, cases []authCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, _ := factory(t)
			tc.setup(h)

			// when
			req := h.NewRequest(method, path)
			if body != nil {
				req = req.WithJSONBody(body)
			}
			if tc.cookie != "" {
				req = req.WithCookie(tc.cookie)
			}
			status, respBody := req.Do()

			// then
			require.Equal(t, tc.wantCode, status)
			assert.Contains(t, string(respBody), tc.wantBody)
		})
	}
}

func RunAuthFailureSuite[H any](t *testing.T, factory func(t *testing.T) (*Harness, H), method, path string, body any) {
	t.Helper()

	runAuthCases(t, factory, method, path, body, baseAuthFailureCases())
}

func RunPermissionFailureSuite[H any](t *testing.T, factory func(t *testing.T) (*Harness, H), method, path string, body any, perm authzsvc.Permission) {
	t.Helper()

	cases := append(baseAuthFailureCases(), authCase{
		name:   "insufficient permissions",
		cookie: "valid-cookie",
		setup: func(h *Harness) {
			userID := uuid.New()
			h.ExpectValidSession("valid-cookie", userID)
			h.ExpectHasPermission(userID, perm, false)
		},
		wantCode: http.StatusForbidden,
		wantBody: "insufficient permissions",
	})

	runAuthCases(t, factory, method, path, body, cases)
}

func NewHarness(t *testing.T) *Harness {
	t.Helper()
	sessionRepo := repository.NewMockSessionRepository(t)
	userRepo := repository.NewMockUserRepository(t)
	authzService := authzsvc.NewMockService(t)
	settingsService := settingssvc.NewMockService(t)

	settingsService.EXPECT().GetInt(mock.Anything, mock.Anything).Return(30).Maybe()
	settingsService.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("").Maybe()

	return &Harness{
		T:                t,
		App:              fiber.New(),
		SessionManager:   session.NewManager(sessionRepo, userRepo, authzService, settingsService),
		TwoFactorCookies: cookie.NewBuilder(settingsService, twofactor.ChallengeCookieName, cookie.Fixed(twofactor.ChallengeTTL)),
		TrustedDevices:   cookie.NewBuilder(settingsService, twofactor.TrustedDeviceCookieName, cookie.Fixed(twofactor.TrustedDeviceTTL)),
		SessionRepo:      sessionRepo,
		UserRepo:         userRepo,
		SettingsService:  settingsService,
		AuthService:      authsvc.NewMockService(t),
		AuthzService:     authzService,
	}
}

func (h *Harness) ExpectValidSession(cookie string, userID uuid.UUID) {
	h.T.Helper()

	h.SessionRepo.EXPECT().
		GetAuthState(mock.Anything, cookie).
		Return(model.SessionAuthState{UserID: userID, Username: SessionUsername, ExpiresAt: time.Now().Add(time.Hour)}, nil).
		Maybe()
}

func (h *Harness) ExpectInvalidSession(cookie string) {
	h.T.Helper()

	h.SessionRepo.EXPECT().
		GetAuthState(mock.Anything, cookie).
		Return(model.SessionAuthState{}, errors.New("session not found")).
		Maybe()
}

func (h *Harness) ExpectBannedUser(cookie string) {
	h.T.Helper()

	h.SessionRepo.EXPECT().
		GetAuthState(mock.Anything, cookie).
		Return(model.SessionAuthState{UserID: uuid.New(), Banned: true, ExpiresAt: time.Now().Add(time.Hour)}, nil).
		Maybe()
	h.SessionRepo.EXPECT().Delete(mock.Anything, cookie).Return(nil).Maybe()
}

func (h *Harness) ExpectHasPermission(userID uuid.UUID, perm authzsvc.Permission, granted bool) {
	h.T.Helper()

	h.AuthzService.EXPECT().
		Can(mock.Anything, userID, perm).
		Return(granted).
		Maybe()
}

func (h *Harness) NewRequest(method, path string) *Request {
	return &Request{h: h, method: method, path: path, headers: map[string]string{}}
}

func (r *Request) WithCookie(value string) *Request {
	r.cookie = value
	return r
}

func (r *Request) WithNamedCookie(name, value string) *Request {
	r.cookies = append(r.cookies, &http.Cookie{Name: name, Value: value, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return r
}

func (r *Request) WithJSONBody(v any) *Request {
	data, err := json.Marshal(v)
	require.NoError(r.h.T, err)
	r.body = bytes.NewReader(data)
	r.headers["Content-Type"] = "application/json"
	return r
}

func (r *Request) WithRawBody(s string, contentType string) *Request {
	r.body = bytes.NewReader([]byte(s))
	if contentType != "" {
		r.headers["Content-Type"] = contentType
	}
	return r
}

func (r *Request) WithHeader(k, v string) *Request {
	r.headers[k] = v
	return r
}

func (r *Request) Do() (int, []byte) {
	r.h.T.Helper()
	resp := r.DoResponse()
	data, err := io.ReadAll(resp.Body)
	require.NoError(r.h.T, err)
	return resp.StatusCode, data
}

func (r *Request) DoResponse() *http.Response {
	r.h.T.Helper()
	req := httptest.NewRequest(r.method, r.path, r.body)
	for k, v := range r.headers {
		req.Header.Set(k, v)
	}
	if r.cookie != "" {
		req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: r.cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	for _, extra := range r.cookies {
		req.AddCookie(extra)
	}
	resp, err := r.h.App.Test(req, fiber.TestConfig{Timeout: testRequestTimeout, FailOnTimeout: true})
	require.NoError(r.h.T, err)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(r.h.T, err)
	resp.Body = io.NopCloser(bytes.NewReader(data))
	return resp
}

func UnmarshalJSON[T any](t *testing.T, body []byte) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(body, &v))
	return v
}
