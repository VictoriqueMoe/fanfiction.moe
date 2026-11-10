package spec

import (
	"github.com/google/uuid"
)

type (
	SuggestionPage struct {
		Status string
		Limit  int
		Offset int
	}

	NewSuggestion struct {
		AuthorID uuid.UUID
		Body     string
	}

	SuggestionEdit struct {
		ID   uuid.UUID
		Body string
	}

	SuggestionStatusChange struct {
		ID         uuid.UUID
		Status     string
		ResolvedBy uuid.UUID
	}
)
