package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	EmailVerificationToken struct {
		TokenHash    string
		UserID       uuid.UUID
		PendingEmail string
		CurrentEmail string
		ExpiresAt    time.Time
		UsedAt       *time.Time
		CreatedAt    time.Time
	}
)
