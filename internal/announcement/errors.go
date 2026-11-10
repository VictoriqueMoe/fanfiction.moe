package announcement

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound     = fmt.Errorf("announcement not found: %w", daoerr.ErrNotFound)
	ErrEmptyTitle   = errors.New("an announcement needs a title")
	ErrTitleTooLong = errors.New("announcement titles must be 200 characters or fewer")
	ErrEmptyBody    = errors.New("an announcement needs some words")
	ErrBodyTooLong  = errors.New("an announcement can be at most 1 MB")
)
