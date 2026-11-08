package spec

import (
	"github.com/google/uuid"
)

type (
	MediaCategoryListing struct {
		MediaType string
		SignedIn  bool
	}

	NewMediaCategory struct {
		MediaType     string
		Name          string
		CreatedBy     uuid.UUID
		DifferentWork bool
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

	CategoryMerge struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
	}

	CharacterMerge struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
	}

	WranglingPage struct {
		Search string
		Limit  int
		Offset int
	}

	CategoryRename struct {
		ID   uuid.UUID
		Name string
	}

	CategoryMediaTypeChange struct {
		ID        uuid.UUID
		MediaType string
	}

	CategoryReject struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
	}

	CharacterRename struct {
		ID   uuid.UUID
		Name string
	}

	CharacterMove struct {
		ID         uuid.UUID
		CategoryID uuid.UUID
	}

	CategoryNameLookup struct {
		Name      string
		MediaType string
	}

	CharacterNameLookup struct {
		CategoryIDs []uuid.UUID
		Name        string
	}
)
