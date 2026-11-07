package listed

import (
	"errors"
	"fmt"
	"time"
)

type (
	RateLimitedError struct {
		RetryAfter time.Duration
	}
)

var (
	ErrUnknownTitle       = errors.New("that title is not in the list")
	ErrAnilistUnavailable = errors.New("anilist is unavailable")
)

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("anilist asked us to wait %s", e.RetryAfter)
}
