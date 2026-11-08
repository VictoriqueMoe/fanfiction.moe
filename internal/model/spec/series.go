package spec

import (
	"github.com/google/uuid"
)

type (
	NewSeries struct {
		UserID     uuid.UUID
		Title      string
		Summary    string
		IsComplete bool
	}

	SeriesUpdate struct {
		ID         uuid.UUID
		Title      string
		Summary    string
		IsComplete bool
	}

	SeriesFanficRef struct {
		SeriesID uuid.UUID
		FanficID uuid.UUID
	}

	SeriesOrder struct {
		SeriesID  uuid.UUID
		FanficIDs []uuid.UUID
	}

	SeriesListing struct {
		UserID   uuid.UUID
		ViewerID uuid.UUID
		SignedIn bool
		Search   string
		Limit    int
		Offset   int
	}

	FanficSeriesLookup struct {
		FanficID uuid.UUID
		ViewerID uuid.UUID
		SignedIn bool
	}
)
