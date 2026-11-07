package external

import (
	"errors"
)

var (
	ErrNoEngine = errors.New("no source is set up for that media type")
)
