package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	UserTOTP struct {
		UserID       uuid.UUID
		SealedSecret []byte
		ConfirmedAt  *time.Time
		LastUsedStep int64
		CreatedAt    time.Time
	}

	TwoFactorChallenge struct {
		TokenHash string
		UserID    uuid.UUID
		Remember  bool
		Attempts  int
		CreatedAt time.Time
		ExpiresAt time.Time
	}

	LiveTwoFactorChallenge struct {
		TwoFactorChallenge
		Username string
	}
)

func (t *UserTOTP) Enabled() bool {
	return t.ConfirmedAt != nil
}
