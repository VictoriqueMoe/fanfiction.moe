package model

import (
	"time"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	Notification struct {
		ID            int
		UserID        uuid.UUID
		Type          dto.NotificationType
		ReferenceID   uuid.UUID
		ReferenceType string
		Actor         UserSummary
		Message       string
		Read          bool
		CreatedAt     time.Time
		Count         int
	}
)

func (n *Notification) ToResponse() dto.NotificationResponse {
	return dto.NotificationResponse{
		ID:            n.ID,
		Type:          n.Type,
		ReferenceID:   n.ReferenceID,
		ReferenceType: n.ReferenceType,
		Actor: dto.UserResponse{
			ID:          n.Actor.ID,
			Username:    n.Actor.Username,
			DisplayName: n.Actor.DisplayName,
			AvatarURL:   n.Actor.AvatarURL,
			Role:        role.Role(n.Actor.Role),
		},
		Message:   n.Message,
		Read:      n.Read,
		CreatedAt: n.CreatedAt.UTC().Format(time.RFC3339Nano),
		Count:     n.Count,
	}
}
