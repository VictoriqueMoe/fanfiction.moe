package comics

import (
	"errors"
)

var (
	errVineRefused = errors.New("comic vine refused the request")
	errVineNoKey   = errors.New("no comic vine api key is set")
)
