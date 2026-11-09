package httpclient

import (
	"errors"
	"fmt"
	"net/http"
)

type (
	StatusError struct {
		StatusCode int
		Header     http.Header
		Body       []byte
	}
)

var (
	ErrBodyConflict   = errors.New("httpclient: a request carries either a JSON body or a form body, not both")
	ErrBlockedAddress = errors.New("httpclient: refusing to dial non-public address")
)

func (e *StatusError) Error() string {
	if len(e.Body) == 0 {
		return fmt.Sprintf("unexpected status %d", e.StatusCode)
	}

	return fmt.Sprintf("unexpected status %d: %s", e.StatusCode, e.Body)
}
