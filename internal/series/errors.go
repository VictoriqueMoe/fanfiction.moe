package series

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound       = fmt.Errorf("series not found: %w", daoerr.ErrNotFound)
	ErrStoryMissing   = fmt.Errorf("story not found: %w", daoerr.ErrNotFound)
	ErrNotOwner       = errors.New("only the author of the series can change it")
	ErrNotStoryAuthor = errors.New("a series can only hold your own stories")
	ErrAnonymousStory = errors.New("an anonymous story cannot be in a series, because the series would show who wrote it")
	ErrEmptyTitle     = errors.New("a series needs a title")
	ErrTitleTooLong   = errors.New("series titles must be 200 characters or fewer")
	ErrSummaryTooLong = errors.New("series summaries must be 2000 characters or fewer")
	ErrSeriesFull     = errors.New("a series can hold up to 200 stories")
	ErrOrderMismatch  = errors.New("the new order must list every story in the series once")
)
