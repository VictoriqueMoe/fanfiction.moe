package spec

import (
	"github.com/google/uuid"
)

type (
	SubscriptionKind string

	SubscriptionRef struct {
		UserID     uuid.UUID
		TargetKind SubscriptionKind
		TargetID   uuid.UUID
	}

	SubscriptionTarget struct {
		TargetKind SubscriptionKind
		TargetID   uuid.UUID
	}

	SubscriberQuery struct {
		Target        SubscriptionTarget
		StoryLanguage string
	}

	SubscriptionPage struct {
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
		Kind           SubscriptionKind
		Search         string
		Limit          int
		Offset         int
	}

	SubscriptionCounts struct {
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
	}

	SubscriptionLookup struct {
		UserID    uuid.UUID
		Kind      SubscriptionKind
		TargetIDs []uuid.UUID
	}
)

const (
	SubscriptionFanfic    SubscriptionKind = "fanfic"
	SubscriptionUser      SubscriptionKind = "user"
	SubscriptionSeries    SubscriptionKind = "series"
	SubscriptionUniverse  SubscriptionKind = "universe"
	SubscriptionFandom    SubscriptionKind = "fandom"
	SubscriptionCharacter SubscriptionKind = "character"
	SubscriptionPairing   SubscriptionKind = "pairing"
)
