package category

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound          = fmt.Errorf("category not found: %w", daoerr.ErrNotFound)
	ErrCharacterNotFound = fmt.Errorf("character not found: %w", daoerr.ErrNotFound)
	ErrUnknownMediaType  = errors.New("unknown media type")
	ErrEmptyName         = errors.New("a name is required")
	ErrNameTooLong       = errors.New("names must be 100 characters or fewer")
	ErrOverviewTooLong   = errors.New("the overview must be 5000 characters or fewer")
	ErrAlreadyExists     = errors.New("that name already exists here")
	ErrTooManyCategories = errors.New("pick up to two categories")
	ErrNotUniverseOwner  = errors.New("only the universe's owner can add characters to it")
	ErrCannotMerge       = errors.New("only fandoms can be merged, into a different fandom that has not itself been merged")
	ErrForbidden         = errors.New("not allowed to wrangle categories")
	ErrAlreadyReviewed   = errors.New("only fandoms and characters still waiting for review can be rejected")
	ErrBadTarget         = errors.New("pick a different fandom that has not been merged away")
	ErrNotWranglable     = errors.New("original characters and universes belong to their writers and are not wrangled")
)
