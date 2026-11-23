package search

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

type (
	Result struct {
		model.SearchResult
		URL     string
		Stories *model.VisibleStories
	}

	Service interface {
		Search(ctx context.Context, query string, types []model.SearchEntityType, scope spec.SearchScope, page bounds.Page) ([]Result, error)
		QuickSearch(ctx context.Context, query string, types []model.SearchEntityType, scope spec.SearchScope, perType bounds.Page) ([]Result, error)
		ParseTypes(raw string) []model.SearchEntityType
	}

	service struct {
		repo       repository.SearchRepository
		categories repository.CategoryRepository
		blockSvc   block.Service
	}
)

func NewService(repo repository.SearchRepository, categories repository.CategoryRepository, blockSvc block.Service) Service {
	return &service{repo: repo, categories: categories, blockSvc: blockSvc}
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

	return s.withStoryCounts(ctx, decorate(rows), scope)
}

func (s *service) withStoryCounts(ctx context.Context, results []Result, scope spec.SearchScope) ([]Result, error) {
	ids := make([]uuid.UUID, 0, len(results))
	positions := make(map[int]uuid.UUID, len(results))
	for i, result := range results {
		if result.EntityType != model.SearchEntityFandom && result.EntityType != model.SearchEntityUniverse {
			continue
		}

		id, err := uuid.Parse(result.ID)
		if err != nil {
			return nil, fmt.Errorf("search result %s: %w", result.ID, err)
		}

		ids = append(ids, id)
		positions[i] = id
	}
	if len(ids) == 0 {
		return results, nil
	}

	counts, err := s.categories.ListVisibleStoryCounts(ctx, spec.VisibleStoriesLookup{
		CategoryIDs:    ids,
		ReaderID:       scope.ViewerID,
		Languages:      scope.Languages,
		ExcludeUserIDs: scope.ExcludeUserIDs,
	})
	if err != nil {
		return nil, err
	}

	for i, id := range positions {
		if count, ok := counts[id]; ok {
			results[i].Stories = &count
		}
	}

	return results, nil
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
