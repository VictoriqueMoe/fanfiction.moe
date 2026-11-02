package ws

import "errors"

var (
	errSessionMoved = errors.New("session no longer belongs to this user")
	errBanned       = errors.New("account is banned")
)
