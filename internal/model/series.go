package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	Series struct {
		ID           uuid.UUID
		Author       UserSummary
		Title        string
		Summary      string
		Cover        Image
		CoverCaption string
		IsComplete   bool
		CreatedAt    time.Time
		UpdatedAt    time.Time
		StoryCount   int
		HiddenCount  int
		FanficIDs    []uuid.UUID
		UnlistedIDs  []uuid.UUID
	}

	FanficSeries struct {
		SeriesID  uuid.UUID
		Title     string
		Position  int
		PartCount int
	}
)
