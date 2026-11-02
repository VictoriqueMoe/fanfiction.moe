package ws

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	wsInboundMessages = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ws_inbound_messages_total",
			Help: "Number of WebSocket frames received from clients by message type.",
		},
		[]string{"type"},
	)
	wsInboundDropped = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "ws_inbound_dropped_total",
			Help: "Number of inbound WebSocket frames dropped by the per-connection rate limiter.",
		},
	)
	wsConnections = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "ws_connections",
			Help: "Number of WebSocket connections currently open.",
		},
	)
	wsConnectionsTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "ws_connections_total",
			Help: "Number of WebSocket connections opened.",
		},
	)
	wsInboundTokens = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "ws_inbound_limiter_tokens",
			Help:    "Rate limiter tokens remaining when an inbound frame was received.",
			Buckets: []float64{0, 1, 5, 10, 25, 50, 100, 150, 200},
		},
	)
)

func init() {
	prometheus.MustRegister(wsInboundMessages, wsInboundDropped, wsConnections, wsConnectionsTotal, wsInboundTokens)
}

func recordInbound(msgType string, tokens float64) {
	wsInboundMessages.WithLabelValues(msgType).Inc()
	wsInboundTokens.Observe(tokens)
}

func recordDropped() {
	wsInboundDropped.Inc()
}

func recordConnectionOpened() {
	wsConnections.Inc()
	wsConnectionsTotal.Inc()
}

func recordConnectionClosed() {
	wsConnections.Dec()
}
