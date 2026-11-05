package admin

import "errors"

var (
	ErrUserNotFound         = errors.New("user not found")
	ErrProtectedUser        = errors.New("this user cannot be modified")
	ErrUnknownRole          = errors.New("unknown role")
	ErrRoleOutranksActor    = errors.New("cannot grant a role equal to or above your own")
	ErrImmutableRole        = errors.New("this role's permissions cannot be edited")
	ErrUnknownPermission    = errors.New("unknown permission")
	ErrRestrictedPermission = errors.New("this permission is reserved for admins and cannot be granted to another role")
	ErrNoEmailAddress       = errors.New("your account has no email address set")
	ErrEmptyDisplayName     = errors.New("display name is required")

	ErrBannedGiphyInvalidInput = errors.New("could not recognise a Giphy URL or ID in the input")
	ErrBannedGiphyKindMismatch = errors.New("supplied kind does not match what was extracted from the URL")
)
