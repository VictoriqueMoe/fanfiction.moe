package twofactor

import "errors"

var (
	ErrInvalidCode      = errors.New("that code is not right")
	ErrChallengeExpired = errors.New("signing in took too long, sign in again")
	ErrAlreadyEnabled   = errors.New("two-factor authentication is already on")
	ErrNotEnrolling     = errors.New("start setting up two-factor authentication first")
	ErrNotEnabled       = errors.New("two-factor authentication is not on")
	ErrNotAudited       = errors.New("the change was made, but its audit entry was not written")
	ErrEncryptionKey    = errors.New("TOTP_ENCRYPTION_KEY must be 32 bytes of standard base64")
	ErrSealedSecret     = errors.New("the two-factor secret cannot be opened with TOTP_ENCRYPTION_KEY")
)
