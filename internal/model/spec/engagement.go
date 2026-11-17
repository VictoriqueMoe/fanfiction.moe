package spec

import (
	"github.com/google/uuid"
)

type (
	ViewRecord struct {
		TargetID   uuid.UUID
		ViewerHash string
	}

	ViewCounts struct {
		FanficIDs []uuid.UUID
		Views     []int32
	}

	OwnedDeletion struct {
		ID     uuid.UUID
		UserID uuid.UUID
	}
)
