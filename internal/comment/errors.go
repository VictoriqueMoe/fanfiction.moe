package comment

import "errors"

var (
	ErrEmptyBody       = errors.New("comment body is required")
	ErrBodyTooLong     = errors.New("the comment is too long")
	ErrNotFound        = errors.New("comment not found")
	ErrTargetNotFound  = errors.New("the content being commented on was not found")
	ErrParentElsewhere = errors.New("a reply must answer a comment in the same thread")
	ErrForbidden       = errors.New("not allowed to change this comment")

	ErrNotCommentAuthor = errors.New("not the comment author")
)
