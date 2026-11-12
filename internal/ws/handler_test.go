package ws

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestOriginAllowed(t *testing.T) {
	cases := []struct {
		name    string
		origin  string
		allowed string
		want    bool
	}{
		{"exact match", "https://fanfiction.moe", "https://fanfiction.moe", true},
		{"vite dev server", "http://localhost:5180", "http://localhost:5180", true},
		{"different host", "https://evil.example.com", "https://fanfiction.moe", false},
		{"different scheme", "http://fanfiction.moe", "https://fanfiction.moe", false},
		{"different port", "https://fanfiction.moe:8080", "https://fanfiction.moe", false},
		{"browser with trailing slash is still rejected", "https://fanfiction.moe/", "https://fanfiction.moe", false},
		{"allowed with trailing slash is tolerated", "https://fanfiction.moe", "https://fanfiction.moe/", true},
		{"empty origin rejected", "", "https://fanfiction.moe", false},
		{"empty allowed rejected", "https://fanfiction.moe", "", false},
		{"both empty rejected", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, OriginAllowed(tc.origin, tc.allowed))
		})
	}
}

func TestReplyPong(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{
			name: "the probe nonce is echoed so a client can match the reply to its own probe",
			data: `{"nonce":42}`,
			want: `{"type":"pong","data":{"nonce":42}}`,
		},
		{
			name: "a keepalive ping with no nonce is answered without one",
			data: `{}`,
			want: `{"type":"pong","data":{}}`,
		},
		{
			name: "an absent payload is answered without a nonce",
			data: "",
			want: `{"type":"pong","data":{}}`,
		},
		{
			name: "an unreadable payload is answered without a nonce rather than dropped",
			data: `"not an object"`,
			want: `{"type":"pong","data":{}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			client := NewClient(uuid.New(), nil)

			// when
			replyPong(client, parsePing(json.RawMessage(tt.data)))

			// then
			select {
			case got := <-client.send:
				assert.JSONEq(t, tt.want, string(got))
			default:
				t.Fatal("no pong was queued")
			}
		})
	}
}

func TestHandleWSMessage_AnswersOnlyTheMessagesItKnows(t *testing.T) {
	// given
	hub := NewHub()
	client := NewClient(uuid.New(), nil)

	// when
	handleWSMessage(client, incomingMessage{Type: "watch_posts", Data: json.RawMessage(`{"post_ids":["x"]}`)}, hub, NewMockRoomMembershipChecker(t))

	// then nothing is queued for a message type this site has no use for
	assert.Equal(t, 0, len(client.send))
}

func TestHandleWSMessage_JoinRoomMarksAMemberAsViewing(t *testing.T) {
	// given
	roomID := uuid.New()
	member := uuid.New()
	stranger := uuid.New()

	tests := []struct {
		name        string
		userID      uuid.UUID
		isMember    bool
		wantViewing bool
	}{
		{name: "a member of the conversation is viewing it", userID: member, isMember: true, wantViewing: true},
		{name: "someone outside it is not", userID: stranger, isMember: false, wantViewing: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hub := NewHub()
			checker := NewMockRoomMembershipChecker(t)
			checker.EXPECT().IsRoomMember(mock.Anything, roomID, tt.userID).Return(tt.isMember, nil)

			// when
			handleWSMessage(NewClient(tt.userID, nil), incomingMessage{Type: "join_room", Data: json.RawMessage(`{"room_id":"` + roomID.String() + `"}`)}, hub, checker)

			// then
			assert.Equal(t, tt.wantViewing, hub.IsUserViewing(roomID, tt.userID))
		})
	}
}

func TestHandleWSMessage_LeaveRoomEndsViewing(t *testing.T) {
	// given
	hub := NewHub()
	roomID := uuid.New()
	userID := uuid.New()
	hub.AddViewer(roomID, userID)

	// when
	handleWSMessage(NewClient(userID, nil), incomingMessage{Type: "leave_room", Data: json.RawMessage(`{"room_id":"` + roomID.String() + `"}`)}, hub, NewMockRoomMembershipChecker(t))

	// then
	assert.False(t, hub.IsUserViewing(roomID, userID))
}

func TestStillAuthorised(t *testing.T) {
	// given
	userID := uuid.New()
	otherID := uuid.New()
	errRevoked := errors.New("no rows")

	tests := []struct {
		name        string
		validateFor uuid.UUID
		validateErr error
		banned      bool
		wantErr     error
	}{
		{name: "valid session for the same user passes", validateFor: userID},
		{name: "revoked session fails", validateErr: errRevoked, wantErr: errRevoked},
		{name: "token now belongs to another user fails", validateFor: otherID, wantErr: errSessionMoved},
		{name: "banned account fails even with a valid session", validateFor: userID, banned: true, wantErr: errBanned},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repository.NewMockSessionRepository(t)
			settingsSvc := settings.NewMockService(t)
			mgr := session.NewManager(repo, repository.NewMockUserRepository(t), authz.NewMockService(t), settingsSvc)
			if tt.validateErr != nil {
				repo.EXPECT().GetAuthState(mock.Anything, "tok").Return(model.SessionAuthState{}, tt.validateErr)
			} else {
				repo.EXPECT().GetAuthState(mock.Anything, "tok").Return(model.SessionAuthState{UserID: tt.validateFor, ExpiresAt: time.Now().Add(time.Hour), Banned: tt.banned}, nil)
			}
			if tt.banned {
				repo.EXPECT().Delete(mock.Anything, "tok").Return(nil)
			}

			// when
			err := stillAuthorised(mgr, "tok", userID)

			// then
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}

			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
