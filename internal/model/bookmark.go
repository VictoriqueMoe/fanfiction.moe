package model

import (
	"time"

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
