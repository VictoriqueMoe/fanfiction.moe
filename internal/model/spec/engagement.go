package spec

import (
	"github.com/google/uuid"
)

type (
	ViewRecord struct {
		TargetID   uuid.UUID
		ViewerHash string
	}

	OwnedDeletion struct {
		ID     uuid.UUID
		UserID uuid.UUID
	}
)
