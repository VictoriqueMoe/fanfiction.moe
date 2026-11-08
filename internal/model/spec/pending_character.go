package spec

import (
	"github.com/google/uuid"
)

type (
	PendingCharacter struct {
		FanficID     uuid.UUID
		CategoryID   uuid.UUID
		Name         string
		PairingGroup *int
	}

	PendingCharacterKey struct {
		FanficID uuid.UUID
		Name     string
	}

	PendingCharacterOwner struct {
		FanficID uuid.UUID
		OwnerID  uuid.UUID
	}
)
