package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	SitemapStory struct {
		ID        uuid.UUID
		UpdatedAt time.Time
	}

	SitemapCategory struct {
		ID   uuid.UUID
		Kind string
	}
)
