package subscription

import "errors"

var (
	ErrUnknownKind      = errors.New("subscriptions are to a story, a series or a member")
	ErrNotFound         = errors.New("nothing to subscribe to")
	ErrCannotFollowSelf = errors.New("you cannot follow yourself")
)
