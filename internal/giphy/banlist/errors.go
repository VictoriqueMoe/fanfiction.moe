package banlist

import "errors"

var (
	ErrInvalidKind   = errors.New("invalid kind")
	ErrValueRequired = errors.New("value required")
	ErrInvalidInput  = errors.New("could not recognise a Giphy URL or ID in the input")
	ErrKindMismatch  = errors.New("supplied kind does not match what was extracted from the URL")
)
