package chat

import (
	"errors"
)

var (
	ErrDmsDisabled             = errors.New("this member is not taking messages from you")
	ErrUserNotFound            = errors.New("user not found")
	ErrNotMember               = errors.New("not a member of this conversation")
	ErrMessageNotFound         = errors.New("message not found")
	ErrMissingFields           = errors.New("missing required fields")
	ErrBodyTooLong             = errors.New("the letter is too long")
	ErrCannotDMSelf            = errors.New("cannot message yourself")
	ErrUserBlocked             = errors.New("you cannot message this user")
	ErrMessageDeletePermission = errors.New("you can only delete your own messages")
	ErrMessageEditPermission   = errors.New("you can only edit your own messages")
	ErrLockedNonStaffDM        = errors.New("locked accounts can only message site staff")
	ErrInvalidClientNonce      = errors.New("client nonce must be 16 to 64 letters, digits, hyphens or underscores")
	ErrClientNonceReused       = errors.New("this client nonce was already used for a message in another conversation")
	ErrInvalidCursor           = errors.New("invalid before cursor")
)
