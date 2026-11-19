package spec

import (
	"github.com/google/uuid"
)

type (
	BookmarkUpsert struct {
		UserID    uuid.UUID
		FanficID  uuid.UUID
		Notes     string
		IsPrivate bool
		IsRec     bool
	}

	BookmarkPage struct {
		UserID         uuid.UUID
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
		IncludePrivate bool
		Search         string
		Limit          int
		Offset         int
	}
)
