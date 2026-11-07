package spec

import (
	"github.com/google/uuid"
)

type (
	NewMedia struct {
		TargetID  uuid.UUID
		MediaURL  string
		Filename  string
		SortOrder int
		IsSpoiler bool
	}
)
