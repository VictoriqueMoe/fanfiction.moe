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

	Follow struct {
		TargetID  uuid.UUID
		CreatedAt time.Time
		Title     string
		Username  string
		Total     int32
	}
)
