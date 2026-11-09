package universe

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound         = fmt.Errorf("universe not found: %w", daoerr.ErrNotFound)
	ErrLorePageNotFound = fmt.Errorf("lore page not found: %w", daoerr.ErrNotFound)
	ErrNotOwner         = errors.New("only the universe's owner can change it")
	ErrEmptyName        = errors.New("a universe needs a name")
	ErrTaglineTooLong   = errors.New("the tagline must be 200 characters or fewer")
	ErrOverviewTooLong  = errors.New("the overview must be 5000 characters or fewer")
	ErrEmptyTitle       = errors.New("a lore page needs a title")
	ErrTitleTooLong     = errors.New("lore page titles must be 200 characters or fewer")
	ErrBodyTooLong      = errors.New("a lore page can be at most 1 MB")
	ErrTooManyPages     = errors.New("a universe can have up to 200 lore pages")
	ErrOrderMismatch    = errors.New("the new order must list every lore page once")
)
