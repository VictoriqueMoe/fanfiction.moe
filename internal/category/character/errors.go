package character

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound          = fmt.Errorf("character not found: %w", daoerr.ErrNotFound)
	ErrTooManyCategories = errors.New("pick up to two categories")
	ErrNotUniverseOwner  = errors.New("only the universe's owner can add characters to it")
	ErrListedFandom      = errors.New("this fandom's characters come from its official list: pick one from the list, or add your own original character")
)
