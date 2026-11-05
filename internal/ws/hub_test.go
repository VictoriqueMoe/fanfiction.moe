package ws

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func isKilled(c *Client) bool {
	select {
	case <-c.closeCh:
		return true
	default:
		return false
	}
}

func TestHub_SendToUser_ReachesEveryConnectionOfThatUser(t *testing.T) {
	// given the same user connected from two devices, and another user
	hub := NewHub()
	userID := uuid.New()
	phone := NewClient(userID, nil)
	desktop := NewClient(userID, nil)
	other := NewClient(uuid.New(), nil)
	hub.clients[userID] = []*Client{phone, desktop}
	hub.clients[other.UserID] = []*Client{other}

	// when a message is sent to that user
	hub.SendToUser(userID, Message{Type: "notification"})

	// then it lands on every one of their connections and on nobody else's
	assert.Equal(t, 1, len(phone.send), "phone should receive the message")
	assert.Equal(t, 1, len(desktop.send), "desktop should receive the message")
	assert.Equal(t, 0, len(other.send), "another user must never receive it")
}

func TestHub_SendToUsers_ReachesEachNamedUser(t *testing.T) {
	// given
	hub := NewHub()
	first := NewClient(uuid.New(), nil)
	second := NewClient(uuid.New(), nil)
	bystander := NewClient(uuid.New(), nil)
	hub.clients[first.UserID] = []*Client{first}
	hub.clients[second.UserID] = []*Client{second}
	hub.clients[bystander.UserID] = []*Client{bystander}

	// when
	hub.SendToUsers([]uuid.UUID{first.UserID, second.UserID}, Message{Type: "notification"})

	// then
	assert.Equal(t, 1, len(first.send))
	assert.Equal(t, 1, len(second.send))
	assert.Equal(t, 0, len(bystander.send))
}

func TestHub_SendToUser_ReapsAClientWhoseBufferIsFull(t *testing.T) {
	// given a connection that has stopped reading
	hub := NewHub()
	stuck := NewClient(uuid.New(), nil)
	hub.clients[stuck.UserID] = []*Client{stuck}
	for range sendBufferSize {
		stuck.send <- []byte("{}")
	}

	// when one more message arrives
	hub.SendToUser(stuck.UserID, Message{Type: "notification"})

	// then the hub closes it rather than block every other send
	assert.True(t, isKilled(stuck))
	assert.Empty(t, hub.clients[stuck.UserID])
}

func TestHub_DisconnectUser_KillsEveryConnectionOfThatUser(t *testing.T) {
	// given
	hub := NewHub()
	victim := uuid.New()
	bystander := uuid.New()
	first := NewClient(victim, nil)
	second := NewClient(victim, nil)
	other := NewClient(bystander, nil)
	hub.clients[victim] = []*Client{first, second}
	hub.clients[bystander] = []*Client{other}

	// when
	killed := hub.DisconnectUser(victim)

	// then
	assert.Equal(t, 2, killed)
	assert.True(t, isKilled(first), "first socket should be killed")
	assert.True(t, isKilled(second), "second socket should be killed")
	assert.False(t, isKilled(other), "another user's socket must be untouched")
}

func TestHub_DisconnectUser_UnknownUserIsNoOp(t *testing.T) {
	// given
	hub := NewHub()
	present := NewClient(uuid.New(), nil)
	hub.clients[present.UserID] = []*Client{present}

	// when
	killed := hub.DisconnectUser(uuid.New())

	// then
	assert.Equal(t, 0, killed)
	assert.False(t, isKilled(present), "existing socket must survive")
}

func TestHub_Unregister_RemovesOnlyThatConnection(t *testing.T) {
	// given a user on two devices
	hub := NewHub()
	userID := uuid.New()
	phone := NewClient(userID, nil)
	desktop := NewClient(userID, nil)
	hub.Register(phone)
	hub.Register(desktop)

	// when
	hub.Unregister(phone)

	// then the other device still receives messages
	assert.Equal(t, []*Client{desktop}, hub.clients[userID])
	hub.SendToUser(userID, Message{Type: "notification"})
	assert.Equal(t, 1, len(desktop.send))
}

func TestHub_AddViewerMakesTheUserViewing(t *testing.T) {
	// given
	tests := []struct {
		name        string
		arrange     func(hub *Hub, roomID, userID uuid.UUID)
		wantViewing bool
	}{
		{
			name:        "a cold room is not viewed",
			arrange:     func(hub *Hub, roomID, userID uuid.UUID) {},
			wantViewing: false,
		},
		{
			name: "AddViewer makes the user viewing",
			arrange: func(hub *Hub, roomID, userID uuid.UUID) {
				hub.AddViewer(roomID, userID)
			},
			wantViewing: true,
		},
		{
			name: "closing one of two tabs keeps the user viewing",
			arrange: func(hub *Hub, roomID, userID uuid.UUID) {
				hub.AddViewer(roomID, userID)
				hub.AddViewer(roomID, userID)
				hub.RemoveViewer(roomID, userID)
			},
			wantViewing: true,
		},
		{
			name: "closing the last tab ends viewing",
			arrange: func(hub *Hub, roomID, userID uuid.UUID) {
				hub.AddViewer(roomID, userID)
				hub.RemoveViewer(roomID, userID)
			},
			wantViewing: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hub := NewHub()
			roomID := uuid.New()
			userID := uuid.New()

			// when
			tt.arrange(hub, roomID, userID)

			// then
			assert.Equal(t, tt.wantViewing, hub.IsUserViewing(roomID, userID))
		})
	}
}

func TestHub_IsUserViewing_IsScopedToOneUserAndOneRoom(t *testing.T) {
	// given
	hub := NewHub()
	roomID := uuid.New()
	otherRoomID := uuid.New()
	viewer := uuid.New()
	otherMember := uuid.New()

	// when
	hub.AddViewer(roomID, viewer)

	// then
	assert.True(t, hub.IsUserViewing(roomID, viewer), "the viewer is viewing the room they opened")
	assert.False(t, hub.IsUserViewing(roomID, otherMember), "another member of the same room is not viewing it")
	assert.False(t, hub.IsUserViewing(otherRoomID, viewer), "the viewer is not viewing their other room")
}

func TestHub_UnregisterOfTheLastConnectionEndsViewing(t *testing.T) {
	// given
	hub := NewHub()
	roomID := uuid.New()
	userID := uuid.New()
	client := NewClient(userID, nil)
	hub.Register(client)
	hub.AddViewer(roomID, userID)

	// when
	hub.Unregister(client)

	// then
	assert.False(t, hub.IsUserViewing(roomID, userID))
}
