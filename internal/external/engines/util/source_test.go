package util

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/httpclient"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func refusedFor(seconds string) func(context.Context) error {
	return func(context.Context) error {
		return &httpclient.StatusError{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": []string{seconds}}}
	}
}

func TestSource_LeavesAGapBetweenRequests(t *testing.T) {
	// given a request was just made
	source := NewSource("gap", 50*time.Millisecond)
	require.NoError(t, source.Call(context.Background(), "first", func(context.Context) error { return nil }))

	// when another one follows straight away
	started := time.Now()
	err := source.Call(context.Background(), "second", func(context.Context) error { return nil })

	// then it waited for the gap
	require.NoError(t, err)
	assert.GreaterOrEqual(t, time.Since(started), 50*time.Millisecond)
}

func TestSource_SaysHowLongItIsAskedToWait(t *testing.T) {
	// given
	source := NewSource("asks", 0)

	// when
	err := source.Call(context.Background(), "titles", refusedFor("29"))

	// then
	limited, ok := errors.AsType[*engine.RateLimitedError](err)
	require.True(t, ok)
	assert.Equal(t, 30*time.Second, limited.RetryAfter)
}

func TestSource_HoldsTheNextRequestForAsLongAsItIsAsked(t *testing.T) {
	// given
	source := NewSource("holds", 0)
	rateLimited := testutil.ToFloat64(sourceRequests.WithLabelValues("holds", outcomeRateLimited))

	// when
	asked := time.Now()
	err := source.Call(context.Background(), "titles", refusedFor("29"))

	// then the next request waits the 30 seconds out, and the refusal is counted
	require.Error(t, err)
	assert.False(t, source.next.Before(asked.Add(30*time.Second)))
	assert.Equal(t, rateLimited+1, testutil.ToFloat64(sourceRequests.WithLabelValues("holds", outcomeRateLimited)))
}

func TestSource_CallsAnyOtherFailureUnavailable(t *testing.T) {
	// given
	source := NewSource("down", 0)

	// when
	err := source.Call(context.Background(), "titles", func(context.Context) error {
		return &httpclient.StatusError{StatusCode: http.StatusBadGateway}
	})

	// then
	assert.ErrorIs(t, err, engine.ErrUnavailable)
}
