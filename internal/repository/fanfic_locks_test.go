package repository

import (
	"testing"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCountLocks_LocksOnlyWhatASaveChanges(t *testing.T) {
	gosick, spice := uuid.New(), uuid.New()
	posted := spec.FanficFields{Status: "complete", Rating: "teen", Visibility: "public"}
	current := &model.FanficCountState{Status: "complete", Rating: "teen", Visibility: "public", Tags: []string{"Lamps", "Rain"}, CategoryIDs: []uuid.UUID{gosick}}

	tests := []struct {
		name      string
		current   *model.FanficCountState
		fields    spec.FanficFields
		relations spec.FanficRelations
		tags      []string
		locks     spec.CountLocks
	}{
		{
			name:      "an edit that changes no tags, fandoms or counted fields locks nothing",
			current:   current,
			fields:    posted,
			relations: spec.FanficRelations{Tags: []string{"rain", "Lamps"}, CategoryIDs: []uuid.UUID{gosick}},
		},
		{
			name:      "changing tags locks only the tags added and taken off",
			current:   current,
			fields:    posted,
			relations: spec.FanficRelations{Tags: []string{"Lamps", "Fog"}, CategoryIDs: []uuid.UUID{gosick}},
			tags:      []string{"Rain", "Fog"},
		},
		{
			name:      "changing the rating locks every tag and fandom the story has or will have",
			current:   current,
			fields:    spec.FanficFields{Status: "complete", Rating: "mature", Visibility: "public"},
			relations: spec.FanficRelations{Tags: []string{"Lamps", "Fog"}, CategoryIDs: []uuid.UUID{gosick}},
			tags:      []string{"Lamps", "Rain", "Lamps", "Fog"},
			locks:     spec.CountLocks{IDs: []uuid.UUID{gosick, gosick}},
		},
		{
			name:      "making it members-only locks its tags and fandoms, whose counts follow who may read it",
			current:   current,
			fields:    spec.FanficFields{Status: "complete", Rating: "teen", Visibility: "registered"},
			relations: spec.FanficRelations{Tags: []string{"Lamps", "Rain"}, CategoryIDs: []uuid.UUID{gosick}},
			tags:      []string{"Lamps", "Rain", "Lamps", "Rain"},
			locks:     spec.CountLocks{IDs: []uuid.UUID{gosick, gosick}},
		},
		{
			name:      "opening a link-only story to everyone locks its tags and fandoms",
			current:   &model.FanficCountState{Status: "complete", Rating: "teen", Visibility: "unlisted", Tags: []string{"Lamps"}, CategoryIDs: []uuid.UUID{gosick}},
			fields:    posted,
			relations: spec.FanficRelations{Tags: []string{"Lamps"}, CategoryIDs: []uuid.UUID{gosick}},
			tags:      []string{"Lamps", "Lamps"},
			locks:     spec.CountLocks{IDs: []uuid.UUID{gosick, gosick}},
		},
		{
			name:      "moving it to another fandom locks both",
			current:   current,
			fields:    posted,
			relations: spec.FanficRelations{Tags: []string{"Lamps", "Rain"}, CategoryIDs: []uuid.UUID{spice}},
			locks:     spec.CountLocks{IDs: []uuid.UUID{gosick, spice}},
		},
		{
			name:      "taking every fandom away also locks No fandom",
			current:   current,
			fields:    posted,
			relations: spec.FanficRelations{Tags: []string{"Lamps", "Rain"}},
			locks:     spec.CountLocks{IDs: []uuid.UUID{gosick}, Scopes: []string{model.NoFandomScope}},
		},
		{
			name:      "a new story locks its tags and fandoms, and the kind of any fandom it adds",
			fields:    posted,
			relations: spec.FanficRelations{Tags: []string{"Lamps"}, CategoryIDs: []uuid.UUID{gosick}, NewFandoms: []spec.NewMediaCategory{{MediaType: "books"}}},
			tags:      []string{"Lamps"},
			locks:     spec.CountLocks{IDs: []uuid.UUID{gosick}, Scopes: []string{"books"}},
		},
		{
			name:      "a new story with no fandom locks No fandom",
			fields:    posted,
			relations: spec.FanficRelations{Tags: []string{"Lamps"}},
			tags:      []string{"Lamps"},
			locks:     spec.CountLocks{Scopes: []string{model.NoFandomScope}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			tags, locks := countLocks(tc.current, tc.fields, tc.relations)

			// then
			assert.Equal(t, tc.tags, tags)
			assert.Equal(t, tc.locks, locks)
		})
	}
}
