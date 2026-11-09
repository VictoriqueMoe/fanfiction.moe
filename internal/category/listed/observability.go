package listed

import (
	"errors"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	tracerName = "fanfiction.moe/internal/category/listed"

	triggerPick       = "pick"
	triggerBackground = "background"

	failureRateLimited = "rate_limited"
	failureUnavailable = "unavailable"
	failureSave        = "save"
	failureOther       = "other"
)

var (
	titlesFetched = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "outside_titles_fetched_total",
			Help: "Outside titles fetched from their source and saved, by kind and by what asked for them (a writer's pick or the background fill).",
		},
		[]string{"kind", "trigger"},
	)
	titlesNotReturned = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "outside_titles_not_returned_total",
			Help: "Outside titles asked for that the source did not return, so they are marked fetched with no details, by kind.",
		},
		[]string{"kind"},
	)
	fetchFailures = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "outside_title_fetch_failures_total",
			Help: "Batches of outside titles that could not be fetched or saved, by kind, trigger and reason. The titles stay queued or unfetched for the next run.",
		},
		[]string{"kind", "trigger", "reason"},
	)
)

func init() {
	prometheus.MustRegister(titlesFetched, titlesNotReturned, fetchFailures)
}

func failureReason(err error) string {
	if _, ok := errors.AsType[*engine.RateLimitedError](err); ok {
		return failureRateLimited
	}
	if errors.Is(err, engine.ErrUnavailable) {
		return failureUnavailable
	}

	return failureOther
}

func recordFetched(kind model.ExternalKind, trigger string, requested []model.ExternalRef, entries []spec.ExternalEntry) {
	returned := make(map[model.ExternalRef]bool, len(entries))
	for _, entry := range entries {
		returned[entry.ExternalRef] = true
	}

	notReturned := 0
	for _, ref := range requested {
		if !returned[ref] {
			notReturned++
		}
	}

	titlesFetched.WithLabelValues(string(kind), trigger).Add(float64(len(requested)))
	titlesNotReturned.WithLabelValues(string(kind)).Add(float64(notReturned))
}
