package spec

import (
	"github.com/google/uuid"
)

type (
	UniverseDetails struct {
		CategoryID uuid.UUID
		Name       string
		Tagline    string
		Overview   string
		IsOpen     bool
	}

	UniversePage struct {
		OwnerID  *uuid.UUID
		SignedIn bool
		Search   string
		Limit    int
		Offset   int
	}

	NewLorePage struct {
		CategoryID uuid.UUID
		Title      string
		Body       string
	}

	LorePageUpdate struct {
		ID    uuid.UUID
		Title string
		Body  string
	}

	LoreOrder struct {
		CategoryID uuid.UUID
		PageIDs    []uuid.UUID
	}

	CharacterProfile struct {
		ID          uuid.UUID
		Description string
		Backstory   string
		IsOpen      bool
	}

	CharacterImage struct {
		ID           uuid.UUID
		ImageURL     string
		ThumbnailURL string
	}

	CharacterRelationship struct {
		RelatedID uuid.UUID
		Label     string
	}

	CharacterRelationships struct {
		CharacterID   uuid.UUID
		Relationships []CharacterRelationship
	}

	FanficInspirations struct {
		FanficID      uuid.UUID
		InspiredByIDs []uuid.UUID
	}

	FanficInspiration struct {
		FanficID     uuid.UUID
		InspiredByID uuid.UUID
	}
)
