package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	Subscription struct {
		TargetKind string
		TargetID   uuid.UUID
		CreatedAt  time.Time
	}
)
