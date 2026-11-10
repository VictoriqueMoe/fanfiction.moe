package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	SuggestionOpen     = "open"
	SuggestionDone     = "done"
	SuggestionArchived = "archived"
)

type (
	Suggestion struct {
		ID         uuid.UUID
		Author     UserSummary
		Body       string
		Status     string
		ResolvedAt *time.Time
		CreatedAt  time.Time
	}
)
