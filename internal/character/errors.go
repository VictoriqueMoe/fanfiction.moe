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
	ErrNotOwner          = errors.New("only the character's creator or the universe's owner can change this character")
	ErrDescriptionLong   = errors.New("the description must be 500 characters or fewer")
	ErrBackstoryTooLong  = errors.New("a backstory can be at most 1 MB")
	ErrTooManyLinks      = errors.New("a character can have up to 50 relationships")
	ErrBadRelationship   = errors.New("each relationship needs a label of up to 60 characters and another character from the same fandom or universe")
)
