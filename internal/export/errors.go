package export

import (
	"errors"
)

var (
	ErrUnknownFormat = errors.New("unknown download format")
	ErrNotStored     = errors.New("picture is not stored on this site")
)
