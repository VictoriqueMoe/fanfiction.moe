package spec

import (
	"github.com/google/uuid"
)

type (
	CategorySearch struct {
		Query     string
		Kind      string
		MediaType string
		Limit     int
	}

	MediaCategoryListing struct {
		MediaType string
		SignedIn  bool
	}

	NewMediaCategory struct {
		MediaType string
		Name      string
		CreatedBy uuid.UUID
	}

	NewUniverse struct {
		OwnerID  uuid.UUID
		Name     string
		Overview string
	}

	NewCharacter struct {
		CategoryID uuid.UUID
		Name       string
		IsOriginal bool
		OwnerID    *uuid.UUID
		Status     string
		CreatedBy  uuid.UUID
	}

	CharacterSearch struct {
		CategoryIDs []uuid.UUID
		Query       string
		Limit       int
	}

	CategoryMerge struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
	}

	CharacterMerge struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
	}
)
