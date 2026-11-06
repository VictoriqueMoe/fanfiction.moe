package category

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound         = fmt.Errorf("category not found: %w", daoerr.ErrNotFound)
	ErrUnknownMediaType = errors.New("unknown media type")
	ErrEmptyName        = errors.New("a name is required")
	ErrNameTooLong      = errors.New("names must be 100 characters or fewer")
	ErrOverviewTooLong  = errors.New("the overview must be 5000 characters or fewer")
	ErrAlreadyExists    = errors.New("that name already exists here")
)
