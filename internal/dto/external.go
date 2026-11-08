package dto

import (
	"github.com/google/uuid"
)

const (
	ExternalLoading = "loading"
	ExternalReady   = "ready"
)

type (
	PendingCharactersResponse struct {
		Names []string `json:"names"`
	}

	FandomCharactersResponse struct {
		CategoryID uuid.UUID `json:"category_id"`
	}

	CharacterDetailsResponse struct {
		CharacterID uuid.UUID `json:"character_id"`
	}
)
