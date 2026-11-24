package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	UniverseSummary struct {
		ID             uuid.UUID
		Name           string
		Tagline        string
		Cover          Image
		Owner          UserSummary
		StoryCount     int
		HiddenCount    int
		CharacterCount int
	}

	LorePageSummary struct {
		ID        uuid.UUID
		Title     string
		Position  int
		UpdatedAt time.Time
	}

	LorePage struct {
		ID           uuid.UUID
		CategoryID   uuid.UUID
		Title        string
		Body         string
		Position     int
		CreatedAt    time.Time
		UpdatedAt    time.Time
		UniverseName string
		OwnerID      uuid.UUID
		Previous     *LorePageSummary
		Next         *LorePageSummary
	}
)
