package controllers

import (
	"errors"
	"net/http"
	"testing"

	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/series"
	"fanfiction.moe/internal/user"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func staffHarness(t *testing.T) (*testutil.Harness, *user.MockService) {
	t.Helper()

	h := testutil.NewHarness(t)
	users := user.NewMockService(t)
	s := &Service{UserService: users}
	s.setupStaffRoute(h.App)

	return h, users
}

func TestStaff_OK(t *testing.T) {
	// given
	h, users := staffHarness(t)
	users.EXPECT().ListStaff(mock.Anything).Return([]*dto.UserResponse{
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
	h, users := staffHarness(t)
	users.EXPECT().ListStaff(mock.Anything).Return(nil, errors.New("boom"))

	// when
	status, _ := h.NewRequest("GET", "/staff").Do()

	// then
	require.Equal(t, http.StatusInternalServerError, status)
}

func TestMemberLists_FindTheMemberByUsername(t *testing.T) {
	// given a member's series list, asked for by username, and a username nobody has
	h := testutil.NewHarness(t)
	users := user.NewMockService(t)
	seriesSvc := series.NewMockService(t)
	member := uuid.New()
	users.EXPECT().IDByUsername(mock.Anything, "marginalia").Return(member, nil)
	users.EXPECT().IDByUsername(mock.Anything, "nobody").Return(uuid.Nil, user.ErrUserNotFound)
	seriesSvc.EXPECT().ListByUser(mock.Anything, member, spec.Reader{Languages: []string{}}, "", mock.Anything).Return(&dto.SeriesListResponse{}, nil)
	s := &Service{UserService: users, SeriesService: seriesSvc}
	h.App.Get("/users/:username/series", s.listUserSeries)

	// when
	found, _ := h.NewRequest(http.MethodGet, "/users/marginalia/series").Do()
	missing, _ := h.NewRequest(http.MethodGet, "/users/nobody/series").Do()

	// then
	assert.Equal(t, http.StatusOK, found)
	assert.Equal(t, http.StatusNotFound, missing)
}
