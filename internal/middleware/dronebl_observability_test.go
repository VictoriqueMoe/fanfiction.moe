package middleware

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

func TestBlockedClasses_EveryPublishedClassIsCountedFromZero(t *testing.T) {
	// given the classes DroneBL publishes at dronebl.org/classes, less its test class 1
	published := 18

	// then each one has a counter before its first block, so that block shows up as a rise
	assert.Equal(t, published, testutil.CollectAndCount(droneblBlockedClasses))
}
