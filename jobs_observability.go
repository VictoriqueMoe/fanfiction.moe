package main

import (
	"github.com/prometheus/client_golang/prometheus"
)

const (
	jobTracerName = "fanfiction.moe/jobs"
)

var (
	jobRuns = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduled_job_runs_total",
			Help: "Runs of each scheduled background job, by outcome.",
		},
		[]string{"name", "outcome"},
	)
	jobItems = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduled_job_items_total",
			Help: "Items each scheduled background job reported handling, such as rows cleaned or titles fetched.",
		},
		[]string{"name"},
	)
	jobDuration = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name: "scheduled_job_duration_seconds",
			Help: "Time each run of a scheduled background job took.",
		},
		[]string{"name"},
	)
	jobLastSuccess = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "scheduled_job_last_success_timestamp_seconds",
			Help: "When each scheduled background job last finished without an error.",
		},
		[]string{"name"},
	)
	jobRunningSince = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "scheduled_job_running_since_timestamp_seconds",
			Help: "When the run in progress of each scheduled background job started, 0 while it is idle.",
		},
		[]string{"name"},
	)
	jobInterval = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "scheduled_job_interval_seconds",
			Help: "How often each scheduled background job is meant to run.",
		},
		[]string{"name"},
	)
)

func init() {
	prometheus.MustRegister(jobRuns, jobItems, jobDuration, jobLastSuccess, jobRunningSince, jobInterval)
}
