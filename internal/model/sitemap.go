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

	SitemapStart struct {
		CreatedAt time.Time
		ID        uuid.UUID
	}

	SitemapCategory struct {
		ID   uuid.UUID
		Kind string
	}
)
