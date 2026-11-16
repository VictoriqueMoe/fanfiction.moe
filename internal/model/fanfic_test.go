package model

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestFanficRelationsBatch_For_GivesEachStoryItsOwnPairings(t *testing.T) {
	// given
	story := uuid.New()
	other := uuid.New()
	ichigo := uuid.New()
	rukia := uuid.New()
	pairing := FanficPairing{Kind: PairingRomantic, CharacterIDs: []uuid.UUID{ichigo, rukia}}
	batch := FanficRelationsBatch{
		Characters: map[uuid.UUID][]FanficCharacter{story: {{ID: ichigo}, {ID: rukia}}},
		Pairings:   map[uuid.UUID][]FanficPairing{story: {pairing}},
	}

	// when
	got := batch.For(story)
	untouched := batch.For(other)

	// then
	assert.Equal(t, []FanficPairing{pairing}, got.Pairings)
	assert.Empty(t, untouched.Pairings)
}
