package daoerr

import (
	"errors"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")

	ErrInviteUnavailable = errors.New("invite code is missing or already used")

	ErrUnknownCommentKind = errors.New("unknown comment kind")
)
