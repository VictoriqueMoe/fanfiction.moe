package ws

import (
	"testing"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

func TestRecordInbound_CountsByType(t *testing.T) {
	// given
	wsInboundMessages.Reset()

	// when
	recordInbound("ping", 42)
	recordInbound("ping", 41)
	recordInbound("unknown", 40)

	// then
	assert.Equal(t, 2.0, testutil.ToFloat64(wsInboundMessages.WithLabelValues("ping")))
	assert.Equal(t, 1.0, testutil.ToFloat64(wsInboundMessages.WithLabelValues("unknown")))
}

func TestHubRegisterAndUnregister_KeepTheGaugeHonest(t *testing.T) {
	// given
	before := testutil.ToFloat64(wsConnections)
	hub := NewHub()
	client := NewClient(uuid.New(), nil)

	// when the same connection is unregistered twice
	hub.Register(client)
	opened := testutil.ToFloat64(wsConnections)
	hub.Unregister(client)
	hub.Unregister(client)

	// then the gauge rises once and falls once
	assert.Equal(t, before+1, opened)
	assert.Equal(t, before, testutil.ToFloat64(wsConnections))
}
