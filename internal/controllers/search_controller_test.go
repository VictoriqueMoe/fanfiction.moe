package controllers

import (
	"slices"
	"testing"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/search"

	"github.com/stretchr/testify/assert"
)

func TestPublicTypes(t *testing.T) {
	// given
	everythingButMembers := slices.DeleteFunc(search.AllEntityTypes(), func(t model.SearchEntityType) bool {
		return t == model.SearchEntityUser
	})

	tests := []struct {
		name   string
		raw    string
		parsed []model.SearchEntityType
		want   []model.SearchEntityType
	}{
		{name: "members only when asked for", raw: "user", parsed: []model.SearchEntityType{model.SearchEntityUser}, want: []model.SearchEntityType{model.SearchEntityUser}},
		{name: "the types asked for", raw: "fanfic,fandom", parsed: []model.SearchEntityType{model.SearchEntityFanfic, model.SearchEntityFandom}, want: []model.SearchEntityType{model.SearchEntityFanfic, model.SearchEntityFandom}},
		{name: "everything but members when nothing is asked for", raw: "", parsed: nil, want: everythingButMembers},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			searchSvc := search.NewMockService(t)
			searchSvc.EXPECT().ParseTypes(tt.raw).Return(tt.parsed)
			s := &Service{SearchService: searchSvc}

			// when
			got := s.publicTypes(tt.raw)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}
