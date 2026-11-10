package dto

import (
	"github.com/google/uuid"
)

type (
	ImportRequest struct {
		CategoryIDs []uuid.UUID
		NewFandoms  []CreateCategoryRequest
		NewUniverse *CreateUniverseRequest
		NoFandom    bool
	}

	ImportedStory struct {
		ID       uuid.UUID `json:"id"`
		Title    string    `json:"title"`
		Chapters int       `json:"chapters"`
		Notes    []string  `json:"notes"`
	}

	ImportFailure struct {
		Title  string `json:"title"`
		Reason string `json:"reason"`
	}

	ImportResponse struct {
		Format  string          `json:"format"`
		Stories []ImportedStory `json:"stories"`
		Failed  []ImportFailure `json:"failed"`
	}

	PendingCharactersResponse struct {
		Names []string `json:"names"`
	}
)
