package notification

import "errors"

var (
	ErrUnknownKind      = errors.New("notification: kind is not registered")
	ErrInvalidReference = errors.New("notification: reference is incomplete for its kind")
)
