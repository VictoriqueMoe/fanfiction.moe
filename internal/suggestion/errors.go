package suggestion

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound      = fmt.Errorf("suggestion not found: %w", daoerr.ErrNotFound)
	ErrEmptyBody     = errors.New("a suggestion needs some words")
	ErrBodyTooLong   = errors.New("the suggestion is too long")
	ErrUnknownStatus = errors.New("a suggestion can only be marked done or archived")
	ErrNotAuthor     = errors.New("only the member who made a suggestion can edit it")
)
