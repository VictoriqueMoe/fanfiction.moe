package subscription

import "errors"

var (
	ErrUnknownKind        = errors.New("subscriptions are to a story, a series, a member, a universe, a character or a relationship")
	ErrNotFound           = errors.New("nothing to subscribe to")
	ErrCannotFollowSelf   = errors.New("you cannot follow yourself")
	ErrPairingOfOne       = errors.New("a relationship needs two different characters")
	ErrUnknownPairingKind = errors.New("a relationship is romantic, platonic or other")
)
