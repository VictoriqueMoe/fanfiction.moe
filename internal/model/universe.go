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
		Owner          UserSummary
		StoryCount     int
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
	}

	InspirationLink struct {
		ID         uuid.UUID
		Title      string
		Author     UserSummary
		Status     string
		Visibility string
		Direction  string
	}
)
