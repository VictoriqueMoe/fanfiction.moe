package search

import (
	"context"
	"slices"
	"strings"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
)

type (
	Result struct {
		model.SearchResult
		URL string
	}

	Service interface {
		Search(ctx context.Context, query string, types []model.SearchEntityType, scope spec.SearchScope, page bounds.Page) ([]Result, error)
		QuickSearch(ctx context.Context, query string, types []model.SearchEntityType, scope spec.SearchScope, perType bounds.Page) ([]Result, error)
		ParseTypes(raw string) []model.SearchEntityType
	}

	service struct {
		repo     repository.SearchRepository
		blockSvc block.Service
	}
)

func NewService(repo repository.SearchRepository, blockSvc block.Service) Service {
	return &service{repo: repo, blockSvc: blockSvc}
}

func (s *service) Search(ctx context.Context, query string, types []model.SearchEntityType, scope spec.SearchScope, page bounds.Page) ([]Result, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, nil
	}

	blocked, err := s.blockSvc.GetBlockedIDs(ctx, scope.ViewerID)
	if err != nil {
		return nil, err
	}
	scope.ExcludeUserIDs = blocked

	rows, err := s.repo.Search(ctx, spec.SearchQuery{
		SearchScope: scope,
		Query:       q,
		Types:       types,
		Limit:       page.Limit(),
		Offset:      page.Offset(),
	})
	if err != nil {
		return nil, err
	}

	return decorate(rows), nil
}

func (s *service) QuickSearch(ctx context.Context, query string, types []model.SearchEntityType, scope spec.SearchScope, perType bounds.Page) ([]Result, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, nil
	}

	blocked, err := s.blockSvc.GetBlockedIDs(ctx, scope.ViewerID)
	if err != nil {
		return nil, err
	}
	scope.ExcludeUserIDs = blocked

	rows, err := s.repo.QuickSearch(ctx, spec.QuickSearchQuery{
		SearchScope:  scope,
		Query:        q,
		Types:        types,
		PerTypeLimit: perType.Limit(),
	})
	if err != nil {
		return nil, err
	}

	return decorate(capPerType(rows, perType.Limit())), nil
}

func (s *service) ParseTypes(raw string) []model.SearchEntityType {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "all" {
		return nil
	}

	known := AllEntityTypes()
	parts := strings.Split(raw, ",")
	out := make([]model.SearchEntityType, 0, len(parts))
	for _, p := range parts {
		t := model.SearchEntityType(strings.TrimSpace(p))
		if slices.Contains(known, t) && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

func capPerType(rows []model.SearchResult, perTypeLimit int) []model.SearchResult {
	counts := make(map[model.SearchEntityType]int)
	out := make([]model.SearchResult, 0, len(rows))
	for _, r := range rows {
		if counts[r.EntityType] >= perTypeLimit {
			continue
		}
		counts[r.EntityType]++
		out = append(out, r)
	}
	return out
}

func decorate(rows []model.SearchResult) []Result {
	out := make([]Result, len(rows))
	for i, r := range rows {
		out[i] = Result{SearchResult: r, URL: BuildURL(r)}
	}
	return out
}
