package daoerr

import (
	"errors"
)

var (
	ErrNotFound = errors.New("not found")

	ErrInviteUnavailable = errors.New("invite code is missing or already used")
)
