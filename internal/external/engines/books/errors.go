package books

import (
	"errors"
)

var (
	errQueryTimedOut = errors.New("the query ran past Wikidata's time limit")
)
