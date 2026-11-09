package wikidata

import (
	"errors"
)

var (
	ErrQueryTimedOut = errors.New("the query ran past Wikidata's time limit")
)
