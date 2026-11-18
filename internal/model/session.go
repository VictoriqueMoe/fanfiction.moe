package model

import (
	"time"

	"github.com/google/uuid"
)

type (
	SessionAuthState struct {
		UserID                    uuid.UUID
		Username                  string
		ExpiresAt                 time.Time
		Banned                    bool
		Locked                    bool
		RequiresEmailVerification bool
		HideMature                bool
		StoryLanguages            []string
	}
)
