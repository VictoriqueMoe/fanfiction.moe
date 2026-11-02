package twofactor

import (
	"time"
)

const (
	ChallengeCookieName     = "ffm_2fa"
	ChallengeTTL            = 5 * time.Minute
	MaxChallengeAttempts    = 5
	TrustedDeviceCookieName = "ffm_trusted_device"
	TrustedDeviceTTL        = 30 * 24 * time.Hour
)
