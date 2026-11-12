package anime

import (
	"errors"
)

var (
	errMissingColumn = errors.New("the anime list is missing a column")
	errNoJikan       = errors.New("no Jikan address is set")
)
