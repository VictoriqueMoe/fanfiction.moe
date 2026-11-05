package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	ChatRoomRow struct {
		ID              uuid.UUID
		CreatedBy       *uuid.UUID
		CreatedAt       time.Time
		LastMessageAt   *time.Time
		LastReadAt      *time.Time
		IsMember        bool
		OtherUserID     *uuid.UUID
		OtherLastReadAt *time.Time
	}

	ChatMessageRow struct {
		ID                uuid.UUID
		RoomID            uuid.UUID
		SenderID          uuid.UUID
		SenderUsername    string
		SenderDisplayName string
		SenderAvatarURL   string
		SenderRole        string
		Body              string
		CreatedAt         time.Time
		ReplyToID         *uuid.UUID
		ReplyToSenderID   *uuid.UUID
		ReplyToSenderName *string
		ReplyToBody       *string
		EditedAt          *time.Time
		ClientNonce       string
	}
)

func (r *ChatRoomRow) Unread() bool {
	if r.LastMessageAt == nil {
		return false
	}
	if r.LastReadAt == nil {
		return true
	}

	return r.LastMessageAt.After(*r.LastReadAt)
}
