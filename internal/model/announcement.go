package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	Announcement struct {
		ID           uuid.UUID
		Author       *UserSummary
		Title        string
		Body         string
		Pinned       bool
		CommentCount int
		CreatedAt    time.Time
		UpdatedAt    time.Time
	}
)
