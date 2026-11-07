package engine

import (
	"errors"
	"fmt"
	"time"
)

type (
	RateLimitedError struct {
		Source     string
		RetryAfter time.Duration
	}
)

var (
	ErrUnavailable = errors.New("the source is unavailable")
)

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("%s asked us to wait %s", e.Source, e.RetryAfter)
}
