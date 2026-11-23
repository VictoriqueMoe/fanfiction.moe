package spec

import (
	"github.com/google/uuid"
)

type (
	LoginGrant struct {
		UserID   uuid.UUID
		Remember bool
	}
)
