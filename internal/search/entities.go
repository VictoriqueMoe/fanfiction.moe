package search

import (
	"slices"

	"fanfiction.moe/internal/model"
)

func AllEntityTypes() []model.SearchEntityType {
	srcs := model.SearchSources()
	out := make([]model.SearchEntityType, 0, len(srcs))
	for _, s := range srcs {
		if !slices.Contains(out, s.Type) {
			out = append(out, s.Type)
		}
	}
	return out
}
