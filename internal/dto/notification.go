package dto

import "github.com/google/uuid"

type (
	NotificationType string

	NotifyParams struct {
		RecipientID   uuid.UUID
		Type          NotificationType
		ReferenceID   uuid.UUID
		ReferenceType string
		ActorID       uuid.UUID
		Message       string
		EmailActor    string
		EmailAction   string
		EmailTitle    string
		EmailLink     string
	}

	NotificationResponse struct {
		ID            int              `json:"id"`
		Type          NotificationType `json:"type"`
		ReferenceID   uuid.UUID        `json:"reference_id"`
		ReferenceType string           `json:"reference_type"`
		Actor         UserResponse     `json:"actor"`
		Message       string           `json:"message,omitempty"`
		Read          bool             `json:"read"`
		CreatedAt     string           `json:"created_at"`
		Count         int              `json:"count"`
	}

	NotificationListResponse struct {
		Notifications []NotificationResponse `json:"notifications"`
		Total         int                    `json:"total"`
		Limit         int                    `json:"limit"`
		Offset        int                    `json:"offset"`
	}

	UnreadCountResponse struct {
		Count int `json:"count"`
	}
)

const (
	NotifMention             NotificationType = "mention"
	NotifCommentLiked        NotificationType = "comment_liked"
	NotifContentEdited       NotificationType = "content_edited"
	NotifFanficCommented     NotificationType = "fanfic_commented"
	NotifFanficCommentReply  NotificationType = "fanfic_comment_reply"
	NotifChapterCommented    NotificationType = "chapter_commented"
	NotifChapterCommentReply NotificationType = "chapter_comment_reply"
	NotifFanficCommentLiked  NotificationType = "fanfic_comment_liked"
)
