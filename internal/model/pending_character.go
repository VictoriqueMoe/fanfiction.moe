package model

import (
	"github.com/google/uuid"
)

type (
	PendingCharacter struct {
		FanficID     uuid.UUID
		Name         string
		PairingGroup *int
	}
)
