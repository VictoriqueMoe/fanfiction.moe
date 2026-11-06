package model

import (
	"github.com/google/uuid"
)

type (
	SeededCharacter struct {
		ID   uuid.UUID
		Name string
	}
)
