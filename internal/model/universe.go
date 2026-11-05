package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	UniverseSummaryRow struct {
		ID               uuid.UUID
		Name             string
		Tagline          string
		OwnerID          uuid.UUID
		OwnerUsername    string
		OwnerDisplayName string
		StoryCount       int
		CharacterCount   int
	}

	LorePageSummaryRow struct {
		ID        uuid.UUID
		Title     string
		Position  int
		UpdatedAt time.Time
	}

	LorePageRow struct {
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

	CharacterRelationshipRow struct {
		CharacterID   uuid.UUID
		RelatedID     uuid.UUID
		Label         string
		CharacterName string
		RelatedName   string
	}

	InspirationLinkRow struct {
		ID          uuid.UUID
		Title       string
		AuthorID    uuid.UUID
		Username    string
		DisplayName string
		Status      string
		Visibility  string
		Direction   string
	}
)
