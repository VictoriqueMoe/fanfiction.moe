package controllers

import (
	"net/http"
	"testing"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/controllers/utils/testutil"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetBlockStatus_NeverSaysWhetherTheOtherMemberBlockedYou(t *testing.T) {
	// given a member asking about someone they have not blocked
	h := testutil.NewHarness(t)
	viewer := uuid.New()
	target := uuid.New()
	h.ExpectValidSession("valid-cookie", viewer)
	blocks := block.NewMockService(t)
	blocks.EXPECT().IsBlocked(mock.Anything, viewer, target).Return(false, nil)
	s := &Service{BlockService: blocks, AuthService: h.AuthService, SessionManager: h.SessionManager}
	for _, setup := range s.getAllBlockRoutes() {
		setup(h.App)
	}

	// when
	status, body := h.NewRequest(http.MethodGet, "/users/"+target.String()+"/block-status").WithCookie("valid-cookie").Do()

	// then only their own block is reported, and the strict mock sees no question about the other direction
	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"blocking":false}`, string(body))
}
