package spec

import (
	"github.com/google/uuid"
)

const (
	CategorySortStories   CategorySort = "popular"
	CategorySortFollowers CategorySort = "followers"
	CategorySortName      CategorySort = "name"
	CategorySortCreated   CategorySort = "created"
)

type (
	CategorySort string

	MediaCategoryListing struct {
		MediaType      string
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
		Letter         string
		Search         string
		Sort           CategorySort
		Ascending      bool
		Limit          int
		Offset         int
	}

	MediaTypeTotalsLookup struct {
		Slug           string
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
	}

	CatalogueCounts struct {
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
	}

	VisibleStoriesLookup struct {
		CategoryIDs    []uuid.UUID
		ReaderID       uuid.UUID
		Languages      []string
		ExcludeUserIDs []uuid.UUID
	}

	CountLocks struct {
		IDs        []uuid.UUID
		StoryIDs   []uuid.UUID
		FiledIn    []uuid.UUID
		Scopes     []string
		FollowedBy uuid.UUID
		ReactedBy  uuid.UUID
	}

	NewMediaCategory struct {
		MediaType     string
		Name          string
		CreatedBy     uuid.UUID
		DifferentWork bool
	}

	CategoryMerge struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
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

	CategoryNameLookup struct {
		Name      string
		MediaType string
	}

	CategoriesWrittenBy struct {
		UserID uuid.UUID
		Limit  int
	}

	UniversesOfOwner struct {
		OwnerID        uuid.UUID
		IncludeDeleted bool
	}

	UniverseDelete struct {
		CategoryID uuid.UUID
		UniverseID uuid.UUID
		OwnerID    uuid.UUID
	}
)
