package universe

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound          = fmt.Errorf("universe not found: %w", daoerr.ErrNotFound)
	ErrLorePageNotFound  = fmt.Errorf("lore page not found: %w", daoerr.ErrNotFound)
	ErrCharacterNotFound = fmt.Errorf("character not found: %w", daoerr.ErrNotFound)
	ErrNotOwner          = errors.New("only the universe's owner can change it")
	ErrNotCharacterOwner = errors.New("only the character's creator or the universe's owner can change this character")
	ErrEmptyName         = errors.New("a universe needs a name")
	ErrNameTooLong       = errors.New("names must be 100 characters or fewer")
	ErrTaglineTooLong    = errors.New("the tagline must be 200 characters or fewer")
	ErrOverviewTooLong   = errors.New("the overview must be 5000 characters or fewer")
	ErrEmptyTitle        = errors.New("a lore page needs a title")
	ErrTitleTooLong      = errors.New("lore page titles must be 200 characters or fewer")
	ErrBodyTooLong       = errors.New("a lore page can be at most 1 MB")
	ErrTooManyPages      = errors.New("a universe can have up to 200 lore pages")
	ErrOrderMismatch     = errors.New("the new order must list every lore page once")
	ErrDescriptionLong   = errors.New("the description must be 500 characters or fewer")
	ErrBackstoryTooLong  = errors.New("a backstory can be at most 1 MB")
	ErrTooManyLinks      = errors.New("a character can have up to 50 relationships")
	ErrBadRelationship   = errors.New("each relationship needs a label of up to 60 characters and another character from the same fandom or universe")
)
