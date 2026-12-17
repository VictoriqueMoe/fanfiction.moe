package model

import "github.com/google/uuid"

type (
	PushInstallation struct {
		ID     string
		UserID uuid.UUID
	}
)
