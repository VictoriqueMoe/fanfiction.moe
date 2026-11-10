package dao

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	SearchDAO interface {
		Search(ctx context.Context, s spec.SearchQuery, tx ...*sql.Tx) ([]model.SearchResult, error)
		Count(ctx context.Context, s spec.SearchQuery, tx ...*sql.Tx) (int, error)
		QuickSearch(ctx context.Context, s spec.QuickSearchQuery, tx ...*sql.Tx) ([]model.SearchResult, error)
	}
)
