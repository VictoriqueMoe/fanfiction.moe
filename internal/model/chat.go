package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	ChatRoom struct {
		ID              uuid.UUID
		CreatedBy       *uuid.UUID
		CreatedAt       time.Time
		LastMessageAt   *time.Time
		LastReadAt      *time.Time
		IsMember        bool
		OtherUserID     *uuid.UUID
		OtherLastReadAt *time.Time
		Members         []User
	}

	ChatMessage struct {
		ID          uuid.UUID
		RoomID      uuid.UUID
		Sender      UserSummary
		Body        string
		CreatedAt   time.Time
		ReplyTo     *ChatReply
		EditedAt    *time.Time
		ClientNonce string
		Media       []Media
	}

	ChatReply struct {
		ID         uuid.UUID
		SenderID   *uuid.UUID
		SenderName *string
		Body       *string
	}
)

func (r *ChatRoom) Unread() bool {
	if r.LastMessageAt == nil {
		return false
	}
	if r.LastReadAt == nil {
		return true
	}

	return r.LastMessageAt.After(*r.LastReadAt)
}
