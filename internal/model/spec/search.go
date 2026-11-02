package spec

import (
	"fanfiction.moe/internal/model"
)

type (
	SearchScope struct {
		Language      string
		SignedIn      bool
		Adult         bool
		IncludeHidden bool
		Parents       []string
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
