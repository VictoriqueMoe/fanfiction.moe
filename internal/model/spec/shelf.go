package spec

import (
	"github.com/google/uuid"
)

type (
	SubscriptionKind string

	BookmarkUpsert struct {
		UserID    uuid.UUID
		FanficID  uuid.UUID
		Notes     string
		IsPrivate bool
		IsRec     bool
	}

	BookmarkPage struct {
		UserID         uuid.UUID
		ViewerID       uuid.UUID
		IncludePrivate bool
		Limit          int
		Offset         int
	}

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
	}

	SeriesPlacesLookup struct {
		FanficID uuid.UUID
		ViewerID uuid.UUID
		SignedIn bool
	}

	SubscriptionRef struct {
		UserID     uuid.UUID
		TargetKind SubscriptionKind
		TargetID   uuid.UUID
	}

	SubscriptionTarget struct {
		TargetKind SubscriptionKind
		TargetID   uuid.UUID
	}
)

const (
	SubscriptionFanfic SubscriptionKind = "fanfic"
	SubscriptionUser   SubscriptionKind = "user"
	SubscriptionSeries SubscriptionKind = "series"
)
