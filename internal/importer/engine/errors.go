package engine

import (
	"errors"
)

var (
	ErrUnsupported    = errors.New("this kind of file cannot be imported")
	ErrUnreadable     = errors.New("the file could not be read")
	ErrEmpty          = errors.New("the file has no story text in it")
	ErrMissingPicture = errors.New("the picture is not in the backup")
)
