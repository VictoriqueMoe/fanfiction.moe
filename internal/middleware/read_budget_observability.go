package middleware

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	storyReads = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "story_reads_total",
			Help: "Story reads charged to read budgets, by who was charged.",
		},
		[]string{"subject"},
	)
	storyReadsRefused = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "story_reads_refused_total",
			Help: "Story reads refused by read budgets, by reason.",
		},
		[]string{"reason"},
	)
)

func init() {
	prometheus.MustRegister(storyReads, storyReadsRefused)
}
