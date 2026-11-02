package controllers

import (
	"errors"
	"net/http"
	"testing"

	"fanfiction.moe/internal/admin"
	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	adminDeps struct {
		admin *admin.MockService
	}
)

const (
	adminCookie = "admin-cookie"
)

func newAdminHarness(t *testing.T) (*testutil.Harness, adminDeps) {
	h := testutil.NewHarness(t)
	deps := adminDeps{admin: admin.NewMockService(t)}

	s := &Service{
		AdminService:    deps.admin,
		AuthService:     h.AuthService,
		AuthzService:    h.AuthzService,
		SessionManager:  h.SessionManager,
		SettingsService: h.SettingsService,
	}
	for _, setup := range s.getAllAdminRoutes() {
		setup(h.App)
	}
	return h, deps
}

func signedInStaff(h *testutil.Harness, perm authz.Permission) uuid.UUID {
	userID := uuid.New()
	h.ExpectValidSession(adminCookie, userID)
	h.ExpectHasPermission(userID, perm, true)

	return userID
}

func TestAdminRoutes_RunThePermissionSuite(t *testing.T) {
	routes := []struct {
		method string
		path   string
		body   any
		perm   authz.Permission
	}{
		{method: http.MethodGet, path: "/admin/users", perm: authz.PermViewUsers},
		{method: http.MethodGet, path: "/admin/users/" + uuid.NewString(), perm: authz.PermViewUsers},
		{method: http.MethodPost, path: "/admin/users/" + uuid.NewString() + "/ban", body: dto.BanUserRequest{Reason: "spam"}, perm: authz.PermBanUser},
		{method: http.MethodPost, path: "/admin/users/" + uuid.NewString() + "/lock", body: dto.LockUserRequest{Reason: "spam"}, perm: authz.PermBanUser},
		{method: http.MethodPost, path: "/admin/users/" + uuid.NewString() + "/reset-password", perm: authz.PermResetPassword},
		{method: http.MethodDelete, path: "/admin/users/" + uuid.NewString(), perm: authz.PermDeleteAnyUser},
		{method: http.MethodPut, path: "/admin/users/" + uuid.NewString() + "/email", body: dto.AdminSetEmailRequest{Email: "a@example.com"}, perm: authz.PermManageUserEmail},
		{method: http.MethodPut, path: "/admin/settings", body: dto.UpdateSettingsRequest{}, perm: authz.PermManageSettings},
		{method: http.MethodGet, path: "/admin/audit-log", perm: authz.PermViewAuditLog},
		{method: http.MethodPost, path: "/admin/invites", perm: authz.PermManageRoles},
		{method: http.MethodPut, path: "/admin/permissions/roles/moderator", body: dto.UpdatePermissionsRequest{}, perm: authz.PermManageRoles},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			testutil.RunPermissionFailureSuite(t, newAdminHarness, route.method, route.path, route.body, route.perm)
		})
	}
}

func TestAdminListUsers_PassesTheSearchAndPage(t *testing.T) {
	// given
	h, deps := newAdminHarness(t)
	signedInStaff(h, authz.PermViewUsers)
	deps.admin.EXPECT().ListUsers(mock.Anything, "vic", bounds.NewPage(20, 40)).Return(&dto.AdminUserListResponse{Total: 1, Users: []dto.AdminUserItem{{Username: "victorique"}}}, nil)

	// when
	status, body := h.NewRequest(http.MethodGet, "/admin/users?search=vic&offset=40").WithCookie(adminCookie).Do()

	// then
	require.Equal(t, http.StatusOK, status)
	got := testutil.UnmarshalJSON[dto.AdminUserListResponse](t, body)
	assert.Equal(t, 1, got.Total)
	assert.Equal(t, "victorique", got.Users[0].Username)
}

func TestAdminBanUser_BansWithTheReason(t *testing.T) {
	// given
	h, deps := newAdminHarness(t)
	actor := signedInStaff(h, authz.PermBanUser)
	target := uuid.New()
	deps.admin.EXPECT().BanUser(mock.Anything, actor, target, "spam links").Return(nil)

	// when
	status, _ := h.NewRequest(http.MethodPost, "/admin/users/"+target.String()+"/ban").WithJSONBody(dto.BanUserRequest{Reason: "spam links"}).WithCookie(adminCookie).Do()

	// then
	assert.Equal(t, http.StatusOK, status)
}

func TestAdminResetPassword_AnswersTheNewPasswordOnce(t *testing.T) {
	// given
	h, deps := newAdminHarness(t)
	actor := signedInStaff(h, authz.PermResetPassword)
	target := uuid.New()
	deps.admin.EXPECT().ResetUserPassword(mock.Anything, actor, target).Return("Xy3kPq9rTz2mWn7v", nil)

	// when
	status, body := h.NewRequest(http.MethodPost, "/admin/users/"+target.String()+"/reset-password").WithCookie(adminCookie).Do()

	// then
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"password":"Xy3kPq9rTz2mWn7v"}`, string(body))
}

func TestAdminCreateInvite_AnswersCreated(t *testing.T) {
	// given
	h, deps := newAdminHarness(t)
	actor := signedInStaff(h, authz.PermManageRoles)
	deps.admin.EXPECT().CreateInvite(mock.Anything, actor).Return(&dto.InviteResponse{Code: "abcd1234", CreatedBy: actor}, nil)

	// when
	status, body := h.NewRequest(http.MethodPost, "/admin/invites").WithCookie(adminCookie).Do()

	// then
	require.Equal(t, http.StatusCreated, status)
	assert.Equal(t, "abcd1234", testutil.UnmarshalJSON[dto.InviteResponse](t, body).Code)
}

func TestAdminGetAuditLog_FiltersByAction(t *testing.T) {
	// given
	h, deps := newAdminHarness(t)
	signedInStaff(h, authz.PermViewAuditLog)
	deps.admin.EXPECT().GetAuditLog(mock.Anything, audit.ActionBanUser, bounds.NewPage(50, 0)).Return(&dto.AuditLogListResponse{Entries: []dto.AuditLogEntryResponse{}}, nil)

	// when
	status, _ := h.NewRequest(http.MethodGet, "/admin/audit-log?action=ban_user").WithCookie(adminCookie).Do()

	// then
	assert.Equal(t, http.StatusOK, status)
}

func TestAdminErrors_MapToTheirStatus(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "a protected target", err: admin.ErrProtectedUser, wantStatus: http.StatusForbidden, wantBody: "this user cannot be modified"},
		{name: "a missing user", err: admin.ErrUserNotFound, wantStatus: http.StatusNotFound, wantBody: "user not found"},
		{name: "a taken email address", err: auth.ErrEmailTaken, wantStatus: http.StatusBadRequest, wantBody: "already in use"},
		{name: "a rejected setting", err: &settings.RejectedError{Err: errors.New("valkey is unreachable")}, wantStatus: http.StatusBadRequest, wantBody: "valkey is unreachable"},
		{name: "anything else", err: errors.New("db down"), wantStatus: http.StatusInternalServerError, wantBody: "admin action failed"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, deps := newAdminHarness(t)
			actor := signedInStaff(h, authz.PermBanUser)
			target := uuid.New()
			deps.admin.EXPECT().ForceLogout(mock.Anything, actor, target).Return(tc.err)

			// when
			status, body := h.NewRequest(http.MethodPost, "/admin/users/"+target.String()+"/force-logout").WithCookie(adminCookie).Do()

			// then
			require.Equal(t, tc.wantStatus, status)
			assert.Contains(t, string(body), tc.wantBody)
		})
	}
}

func TestAdminGetUser_RefusesAnIDThatIsNotAUUID(t *testing.T) {
	// given
	h, _ := newAdminHarness(t)
	signedInStaff(h, authz.PermViewUsers)

	// when
	status, body := h.NewRequest(http.MethodGet, "/admin/users/not-a-uuid").WithCookie(adminCookie).Do()

	// then the strict admin mock sees no lookup
	require.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, string(body), "invalid id")
}
