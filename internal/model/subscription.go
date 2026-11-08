package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	Subscription struct {
		TargetKind string
		TargetID   uuid.UUID
		CreatedAt  time.Time
	}

	CharacterPairingRow struct {
		PartnerID   uuid.UUID
		PartnerName string
		StoryCount  int
	}

	FollowRow struct {
		TargetID  uuid.UUID
		CreatedAt time.Time
		Title     string
		Username  string
		Total     int32
	}

	PairingRow struct {
		ID                uuid.UUID
		FirstCharacterID  uuid.UUID
		SecondCharacterID uuid.UUID
		FirstName         string
		SecondName        string
		FirstOwnerID      *uuid.UUID
		SecondOwnerID     *uuid.UUID
	}
)
