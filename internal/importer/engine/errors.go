package engine

import (
	"errors"
)

var (
	ErrUnsupported = errors.New("this kind of file cannot be imported")
	ErrUnreadable  = errors.New("the file could not be read")
	ErrTooLarge    = errors.New("the file unpacks to more than the import allows")
	ErrEmpty       = errors.New("the file has no story text in it")
)
