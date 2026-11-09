package util

import (
	"github.com/prometheus/client_golang/prometheus"
)

const (
	tracerName = "fanfiction.moe/internal/external/engines/util"

	outcomeOK          = "ok"
	outcomeRateLimited = "rate_limited"
	outcomeUnavailable = "unavailable"
)

var (
	sourceRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "outside_source_requests_total",
			Help: "Requests made to an outside source, by source and outcome.",
		},
		[]string{"source", "outcome"},
	)
	sourceRequestDuration = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name: "outside_source_request_duration_seconds",
			Help: "Time each request to an outside source took, not counting the wait before it.",
		},
		[]string{"source"},
	)
	sourceWait = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "outside_source_wait_seconds_total",
			Help: "Time spent waiting before requests to an outside source, for the gap between requests or the wait the source asked for.",
		},
		[]string{"source"},
	)
)

func init() {
	prometheus.MustRegister(sourceRequests, sourceRequestDuration, sourceWait)
}
