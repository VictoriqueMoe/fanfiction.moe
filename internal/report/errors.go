package report

import "errors"

var (
	ErrMissingFields   = errors.New("target_type, target_id, and reason are required")
	ErrUnknownTarget   = errors.New("that cannot be reported")
	ErrTargetNotFound  = errors.New("there is nothing there to report")
	ErrReasonTooLong   = errors.New("keep the reason under 2,000 characters")
	ErrOwnContent      = errors.New("you cannot report your own writing")
	ErrNotFound        = errors.New("report not found")
	ErrAlreadyResolved = errors.New("this report is already resolved")
	ErrCommentTooLong  = errors.New("keep the note under 2,000 characters")
)
