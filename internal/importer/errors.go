package importer

import (
	"errors"
)

var (
	ErrNeedsCategory   = errors.New("this file does not say which fandom or universe it belongs to; pick one before importing")
	ErrTooManyStories  = errors.New("a backup can bring back at most 500 stories at once")
	ErrNothingImported = errors.New("none of the stories in the file could be imported")
)
