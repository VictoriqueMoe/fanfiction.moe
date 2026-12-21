package controllers

import (
	"errors"
	"net/http"
	"testing"

	"fanfiction.moe/internal/auth/engine"
	"fanfiction.moe/internal/controllers/utils/testutil"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/notification/push"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	phoneDeps struct {
		push          *push.MockService
		notifications *notification.MockService
	}
)

const (
	registerPhonePath = "/push/device"
	phoneCookie       = "valid-cookie"
	phoneID           = "cRz1x_y-2AbCdEfGhIjKlM"
)

func newPhoneHarness(t *testing.T) (*testutil.Harness, phoneDeps) {
	t.Helper()

	h := testutil.NewHarness(t)
	deps := phoneDeps{push: push.NewMockService(t), notifications: notification.NewMockService(t)}
	s := &Service{AuthService: h.AuthService, PushService: deps.push, NotificationService: deps.notifications}

	for _, setup := range append(s.getAllPushRoutes(), s.getAllNotificationRoutes()...) {
		setup(h.App)
	}

	return h, deps
}

func TestRegisterPhone_NeedsALogin(t *testing.T) {
	testutil.RunAuthFailureSuite(t, newPhoneHarness, http.MethodPost, registerPhonePath, dto.PushInstallationRequest{InstallationID: phoneID})
}

func TestRegisterPhone_TiesThePhoneToTheLoginThatAsked(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "a phone", err: nil, want: http.StatusOK},
		{name: "not an installation ID", err: push.ErrInvalidInstallation, want: http.StatusBadRequest},
		{name: "the database is down", err: errors.New("database down"), want: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			h, deps := newPhoneHarness(t)
			h.ExpectValidSession(phoneCookie, uuid.New())
			h.AuthService.EXPECT().Credential(mock.Anything).Return(engine.Credential{Engine: "session", Token: phoneCookie}, nil)
			deps.push.EXPECT().Register(mock.Anything, spec.NewPushInstallation{ID: phoneID, SessionToken: phoneCookie}).Return(tt.err)

			// when
			status, _ := h.NewRequest(http.MethodPost, registerPhonePath).
				WithCookie(phoneCookie).
				WithJSONBody(dto.PushInstallationRequest{InstallationID: phoneID}).
				Do()

			// then
			assert.Equal(t, tt.want, status)
		})
	}
}

func TestGetNotification_NeedsALogin(t *testing.T) {
	testutil.RunAuthFailureSuite(t, newPhoneHarness, http.MethodGet, "/notifications/7", nil)
}

func TestGetNotification_AnswersOnlyForItsOwner(t *testing.T) {
	// given
	h, deps := newPhoneHarness(t)
	reader := uuid.New()
	h.ExpectValidSession(phoneCookie, reader)
	deps.notifications.EXPECT().Get(mock.Anything, 7, reader).Return(&dto.NotificationResponse{ID: 7, Message: "The Grey Wolf"}, nil)
	deps.notifications.EXPECT().Get(mock.Anything, 8, reader).Return(nil, notification.ErrNotFound)

	// when
	ownStatus, body := h.NewRequest(http.MethodGet, "/notifications/7").WithCookie(phoneCookie).Do()
	otherStatus, _ := h.NewRequest(http.MethodGet, "/notifications/8").WithCookie(phoneCookie).Do()

	// then
	require.Equal(t, http.StatusOK, ownStatus)
	assert.Equal(t, "The Grey Wolf", testutil.UnmarshalJSON[dto.NotificationResponse](t, body).Message)
	assert.Equal(t, http.StatusNotFound, otherStatus)
}

func TestGetNotification_LeavesTheUnreadCountAlone(t *testing.T) {
	// given
	h, deps := newPhoneHarness(t)
	reader := uuid.New()
	h.ExpectValidSession(phoneCookie, reader)
	deps.notifications.EXPECT().UnreadCount(mock.Anything, reader).Return(3, nil)

	// when
	status, body := h.NewRequest(http.MethodGet, "/notifications/unread-count").WithCookie(phoneCookie).Do()

	// then
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"count":3}`, string(body))
}
