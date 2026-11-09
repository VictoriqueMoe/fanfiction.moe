package util

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/httpclient"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type (
	Source struct {
		name string
		gap  time.Duration
		mu   sync.Mutex
		next time.Time
	}
)

const (
	defaultRetry = time.Minute
)

func NewSource(name string, gap time.Duration) *Source {
	return &Source{name: name, gap: gap}
}

func (s *Source) Call(ctx context.Context, name string, do func(ctx context.Context) error) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, s.name+" "+name, trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()

	s.mu.Lock()
	defer s.mu.Unlock()

	if wait := time.Until(s.next); wait > 0 {
		select {
		case <-time.After(wait):
			sourceWait.WithLabelValues(s.name).Add(wait.Seconds())
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	pause := s.gap
	defer func() {
		s.next = time.Now().Add(pause)
	}()

	started := time.Now()
	err := do(ctx)
	sourceRequestDuration.WithLabelValues(s.name).Observe(time.Since(started).Seconds())

	if statusErr, ok := errors.AsType[*httpclient.StatusError](err); ok && statusErr.StatusCode == http.StatusTooManyRequests {
		limited := &engine.RateLimitedError{Source: s.name, RetryAfter: retryAfter(statusErr.Header)}
		pause = limited.RetryAfter

		return s.failed(span, outcomeRateLimited, limited)
	}
	if err != nil {
		return s.failed(span, outcomeUnavailable, fmt.Errorf("%w: %s %s: %w", engine.ErrUnavailable, s.name, name, err))
	}

	sourceRequests.WithLabelValues(s.name, outcomeOK).Inc()

	return nil
}

func (s *Source) failed(span trace.Span, outcome string, err error) error {
	sourceRequests.WithLabelValues(s.name, outcome).Inc()
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())

	return err
}

func retryAfter(header http.Header) time.Duration {
	seconds, err := strconv.Atoi(header.Get("Retry-After"))
	if err != nil || seconds <= 0 {
		return defaultRetry
	}

	return time.Duration(seconds+1) * time.Second
}
