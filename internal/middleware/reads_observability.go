package middleware

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	storyReads = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "story_reads_total",
			Help: "Story reads counted by the reading limit, by who was counted.",
		},
		[]string{"subject"},
	)
	storyReadsRefused = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "story_reads_refused_total",
			Help: "Story reads refused by the reading limit, by reason.",
		},
		[]string{"reason"},
	)
)

func init() {
	prometheus.MustRegister(storyReads, storyReadsRefused)
}
