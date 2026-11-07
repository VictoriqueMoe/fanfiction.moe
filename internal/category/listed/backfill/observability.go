package backfill

import (
	"fanfiction.moe/internal/model"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	tracerName = "fanfiction.moe/internal/category/listed/backfill"

	stateFetched   = "fetched"
	stateQueued    = "queued"
	stateUnfetched = "unfetched"
)

var (
	titles = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "outside_titles",
			Help: "Outside titles by kind and state: fetched, queued for a writer, or still to fill in. Counted after every background fill run.",
		},
		[]string{"kind", "state"},
	)
	fillSkipped = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "outside_title_fill_skipped_total",
			Help: "Background fill runs a kind sat out because writers were waiting on titles from the same source.",
		},
		[]string{"kind"},
	)
)

func init() {
	prometheus.MustRegister(titles, fillSkipped)
}

func recordCounts(counts []model.ExternalTitleCounts) {
	for _, kind := range model.ExternalKinds {
		for _, state := range []string{stateFetched, stateQueued, stateUnfetched} {
			titles.WithLabelValues(string(kind), state).Set(0)
		}
	}

	for _, count := range counts {
		titles.WithLabelValues(string(count.Kind), stateFetched).Set(float64(count.Fetched))
		titles.WithLabelValues(string(count.Kind), stateQueued).Set(float64(count.Queued))
		titles.WithLabelValues(string(count.Kind), stateUnfetched).Set(float64(count.Unfetched))
	}
}
