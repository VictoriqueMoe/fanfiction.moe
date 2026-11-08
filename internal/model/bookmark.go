package model

import (
	"time"

	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

type (
	Bookmark struct {
		UserID    uuid.UUID
		FanficID  uuid.UUID
		Notes     string
		IsPrivate bool
		IsRec     bool
		CreatedAt time.Time
		UpdatedAt time.Time
	}
)

func (b Bookmark) ToResponse() dto.BookmarkResponse {
	return dto.BookmarkResponse{
		Notes:     b.Notes,
		IsPrivate: b.IsPrivate,
		IsRec:     b.IsRec,
		CreatedAt: b.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: b.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
