package spec

import (
	"github.com/google/uuid"
)

type (
	NewUniverse struct {
		OwnerID      uuid.UUID
		Name         string
		Overview     string
		CoverCaption string
	}

	UniverseDetails struct {
		CategoryID   uuid.UUID
		Name         string
		Tagline      string
		Overview     string
		CoverCaption string
		IsOpen       bool
	}

	UniverseCoverUpdate struct {
		CategoryID uuid.UUID
		ImageURL   string
	}

	UniversePage struct {
		OwnerID        *uuid.UUID
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
		Search         string
		Limit          int
		Offset         int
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
)
