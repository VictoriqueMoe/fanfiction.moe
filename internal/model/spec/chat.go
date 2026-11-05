package spec

import (
	"time"

	"github.com/google/uuid"
)

type (
	ChatDMPair struct {
		UserA uuid.UUID
		UserB uuid.UUID
	}

	ChatDMMembers struct {
		RoomID uuid.UUID
		UserA  uuid.UUID
		UserB  uuid.UUID
	}

	ChatMemberRef struct {
		RoomID uuid.UUID
		UserID uuid.UUID
	}

	ChatRoomViewer struct {
		RoomID   uuid.UUID
		ViewerID uuid.UUID
	}

	NewChatMessage struct {
		RoomID      uuid.UUID
		SenderID    uuid.UUID
		Body        string
		ReplyToID   *uuid.UUID
		ClientNonce string
	}

	ChatMessageCursorPage struct {
		RoomID     uuid.UUID
		ViewerID   uuid.UUID
		BeforeTime time.Time
		BeforeID   string
		Limit      int
	}

	ChatMessageUpdate struct {
		MessageID uuid.UUID
		Body      string
	}
)
