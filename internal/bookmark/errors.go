package bookmark

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound     = fmt.Errorf("bookmark not found: %w", daoerr.ErrNotFound)
	ErrStoryMissing = fmt.Errorf("story not found: %w", daoerr.ErrNotFound)
	ErrNotesTooLong = errors.New("bookmark notes must be 5000 characters or fewer")
)
