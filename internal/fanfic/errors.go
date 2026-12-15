package fanfic

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/daoerr"
)

var (
	ErrNotFound            = fmt.Errorf("fanfic not found: %w", daoerr.ErrNotFound)
	ErrEmptyTitle          = errors.New("title cannot be empty")
	ErrTitleTooLong        = errors.New("titles must be 200 characters or fewer")
	ErrSummaryTooLong      = errors.New("summaries must be 1250 characters or fewer")
	ErrNotesTooLong        = errors.New("notes must be 5000 characters or fewer")
	ErrEmptyBody           = errors.New("body cannot be empty")
	ErrBodyTooLong         = errors.New("a chapter can be at most 2 MB")
	ErrUnknownGenre        = errors.New("unknown genre")
	ErrEmptyGenre          = errors.New("a genre needs a name")
	ErrGenreTooLong        = errors.New("genres must be 30 characters or fewer")
	ErrGenreExists         = errors.New("that genre already exists")
	ErrTooManyTags         = errors.New("maximum 200 tags allowed")
	ErrTagTooLong          = errors.New("tags must be 120 characters or fewer")
	ErrInvalidRating       = errors.New("invalid rating")
	ErrInvalidWarning      = errors.New("invalid archive warning")
	ErrWarningConflict     = errors.New("\"No archive warnings apply\" cannot be combined with other warnings")
	ErrInvalidStatus       = errors.New("status must be draft, in_progress or complete")
	ErrInvalidVisibility   = errors.New("visibility must be public or registered")
	ErrInvalidLanguage     = errors.New("unknown language")
	ErrTooManyCategories   = errors.New("a story sits in one category, or two for a crossover")
	ErrUnknownCategory     = errors.New("one of the chosen categories does not exist")
	ErrTooManyCharacters   = errors.New("pick up to 20 characters")
	ErrChapterNotesTooLong = errors.New("chapter notes must be 5000 characters or fewer")
	ErrUnknownCharacter    = errors.New("one of the chosen characters does not belong to the story's categories")
	ErrInvalidPairing      = errors.New("a relationship needs at least two characters")
	ErrTooManyPairings     = errors.New("a story can list up to 190 relationships")
	ErrDuplicatePairing    = errors.New("a story lists each relationship of the same characters and kind once")
	ErrNotAuthor           = errors.New("only the author can perform this action")
	ErrOwnStoryKudos       = errors.New("you cannot leave kudos on your own story")
	ErrKudosOff            = errors.New("this writer has turned kudos off")
	ErrClosedUniverse      = errors.New("that universe's owner has closed it to other writers")
	ErrDeletedUniverse     = errors.New("that universe has been deleted by its creator")
	ErrClosedCharacter     = errors.New("that original character's creator has closed them to other writers")
	ErrTooManyInspirations = errors.New("a story can name up to 5 stories that inspired it")
	ErrUnknownInspiration  = errors.New("one of the stories named as an inspiration cannot be found")
	ErrChapterNotFound     = fmt.Errorf("chapter not found: %w", daoerr.ErrNotFound)
	ErrInvalidChapterPage  = errors.New("chapter number must be 1 or more")
	ErrInvalidProfilePlace = errors.New("a story's place on your profile must be 1 or more")
)
