package spec

import (
	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
)

type (
	SearchScope struct {
		ViewerID       uuid.UUID
		Language       string
		Languages      []string
		ExcludeUserIDs []uuid.UUID
		SignedIn       bool
		Adult          bool
		IncludeHidden  bool
		Parents        []string
	}

	SearchQuery struct {
		SearchScope
		Query  string
		Types  []model.SearchEntityType
		Limit  int
		Offset int
	}

	QuickSearchQuery struct {
		SearchScope
		Query        string
		Types        []model.SearchEntityType
		PerTypeLimit int
	}
)
