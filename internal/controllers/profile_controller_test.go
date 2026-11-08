package controllers

import (
	"net/http"
	"testing"

	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/series"
	"fanfiction.moe/internal/user"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMemberLists_FindTheMemberByUsername(t *testing.T) {
	// given a member's series list, asked for by username, and a username nobody has
	h := testutil.NewHarness(t)
	users := user.NewMockService(t)
	seriesSvc := series.NewMockService(t)
	member := uuid.New()
	users.EXPECT().IDByUsername(mock.Anything, "marginalia").Return(member, nil)
	users.EXPECT().IDByUsername(mock.Anything, "nobody").Return(uuid.Nil, user.ErrUserNotFound)
	seriesSvc.EXPECT().ListByUser(mock.Anything, member, uuid.Nil, "", mock.Anything).Return(&dto.SeriesListResponse{}, nil)
	s := &Service{UserService: users, SeriesService: seriesSvc}
	h.App.Get("/users/:username/series", s.listUserSeries)

	// when
	found, _ := h.NewRequest(http.MethodGet, "/users/marginalia/series").Do()
	missing, _ := h.NewRequest(http.MethodGet, "/users/nobody/series").Do()

	// then
	assert.Equal(t, http.StatusOK, found)
	assert.Equal(t, http.StatusNotFound, missing)
}
