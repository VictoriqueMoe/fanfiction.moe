package session

import "errors"

var (
	ErrSessionExpired = errors.New("session expired")
	ErrSessionBanned  = errors.New("the session's account is banned")
	ErrUserNotFound   = errors.New("user not found")
)
