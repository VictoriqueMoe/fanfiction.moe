package dto

import (
	"github.com/google/uuid"
)

const (
	ExternalLoading = "loading"
	ExternalReady   = "ready"
)

type (
	FandomCharactersResponse struct {
		CategoryID uuid.UUID `json:"category_id"`
	}

	CharacterDetailsResponse struct {
		CharacterID uuid.UUID `json:"character_id"`
	}
)
