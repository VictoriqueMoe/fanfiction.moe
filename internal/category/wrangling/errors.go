package wrangling

import "errors"

var (
	ErrForbidden       = errors.New("not allowed to wrangle categories")
	ErrCannotMerge     = errors.New("only fandoms can be merged, into a different fandom that has not itself been merged")
	ErrAlreadyReviewed = errors.New("only fandoms and characters still waiting for review can be rejected")
	ErrBadTarget       = errors.New("pick a different fandom that has not been merged away")
	ErrNotWranglable   = errors.New("original characters and universes belong to their writers and are not wrangled")
	ErrNoStories       = errors.New("choose at least one story in this fandom to move")
	ErrBadCharacter    = errors.New("each character must come from this fandom's stories and go to a character in the fandom they are moving to")
	ErrNoCreator       = errors.New("this character was not added by a member, so it cannot become anyone's own character")
)
