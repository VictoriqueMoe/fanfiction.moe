package model

import (
	"time"
)

type (
	SearchEntityType string

	SearchResult struct {
		EntityType        SearchEntityType
		ID                string
		ParentID          *string
		ParentTitle       *string
		Title             string
		AuthorUsername    string
		AuthorDisplayName string
		CreatedAt         time.Time
		Rank              float64
		Exact             bool
	}
)

const (
	SearchEntityFanfic    SearchEntityType = "fanfic"
	SearchEntityFandom    SearchEntityType = "fandom"
	SearchEntityUniverse  SearchEntityType = "universe"
	SearchEntityCharacter SearchEntityType = "character"
	SearchEntityUser      SearchEntityType = "user"
	SearchEntityTitle     SearchEntityType = "title"

	SearchEntityAnnouncement SearchEntityType = "announcement"
)
