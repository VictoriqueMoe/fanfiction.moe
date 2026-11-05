package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	Series struct {
		ID          uuid.UUID
		UserID      uuid.UUID
		Title       string
		Summary     string
		IsComplete  bool
		CreatedAt   time.Time
		UpdatedAt   time.Time
		Username    string
		DisplayName string
		StoryCount  int
	}

	SeriesPlace struct {
		SeriesID  uuid.UUID
		Title     string
		Position  int
		PartCount int
	}
)
