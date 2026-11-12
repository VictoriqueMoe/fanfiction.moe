package subscription

import "errors"

var (
	ErrUnknownKind        = errors.New("subscriptions are to a story, a series, a member, a universe, a character or a pairing")
	ErrNotFound           = errors.New("nothing to subscribe to")
	ErrCannotFollowSelf   = errors.New("you cannot follow yourself")
	ErrPairingOfOne       = errors.New("a pairing needs two different characters")
	ErrUnknownPairingKind = errors.New("a pairing is romantic or platonic")
)
