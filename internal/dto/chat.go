package dto

import (
	"github.com/google/uuid"
)

const (
	DMsFromNobody    = "nobody"
	DMsFromFollowing = "following"
	DMsFromEveryone  = "everyone"
)

type (
	SendMessageRequest struct {
		Body        string     `json:"body"`
		ReplyToID   *uuid.UUID `json:"reply_to_id,omitempty"`
		ClientNonce string     `json:"client_nonce,omitempty"`
	}

	SendDMRequest struct {
		Body        string `json:"body"`
		ClientNonce string `json:"client_nonce,omitempty"`
	}

	EditMessageRequest struct {
		Body string `json:"body"`
	}

	ChatMessageReplyPreview struct {
		ID         uuid.UUID `json:"id"`
		SenderID   uuid.UUID `json:"sender_id"`
		SenderName string    `json:"sender_name"`
		Body       string    `json:"body"`
	}

	ResolveDMResponse struct {
		Room      *ChatRoomResponse `json:"room"`
		Recipient UserResponse      `json:"recipient"`
	}

	SendDMResponse struct {
		Room    ChatRoomResponse    `json:"room"`
		Message ChatMessageResponse `json:"message"`
	}

	ChatRoomResponse struct {
		ID            uuid.UUID      `json:"id"`
		Members       []UserResponse `json:"members"`
		CreatedAt     string         `json:"created_at"`
		LastMessageAt string         `json:"last_message_at,omitempty"`
		OtherReadAt   string         `json:"other_read_at,omitempty"`
		Unread        bool           `json:"unread"`
	}

	ChatRoomListResponse struct {
		Rooms []ChatRoomResponse `json:"rooms"`
	}

	ChatMessageResponse struct {
		ID          uuid.UUID                `json:"id"`
		RoomID      uuid.UUID                `json:"room_id"`
		Sender      UserResponse             `json:"sender"`
		Body        string                   `json:"body"`
		CreatedAt   string                   `json:"created_at"`
		Media       []MediaResponse          `json:"media"`
		ReplyTo     *ChatMessageReplyPreview `json:"reply_to,omitempty"`
		EditedAt    string                   `json:"edited_at,omitempty"`
		ClientNonce string                   `json:"client_nonce,omitempty"`
	}

	ChatMessageListResponse struct {
		Messages []ChatMessageResponse `json:"messages"`
		Limit    int                   `json:"limit"`
	}

	ChatUnreadResponse struct {
		Count int `json:"count"`
	}
)
