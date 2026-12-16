package fanfic

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	fanficparams "fanfiction.moe/internal/fanfic/params"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

func (s *service) listFilter(ctx context.Context, reader spec.Reader, params fanficparams.ListParams) (spec.FanficListFilter, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return spec.FanficListFilter{}, fmt.Errorf("blocked users: %w", err)
	}

	minWords, maxWords := params.WordRange()

	filter := spec.FanficListFilter{
		Reader:         reader,
		CategoryID:     params.CategoryID,
		NoFandom:       params.NoFandom,
		Ratings:        params.Ratings(),
		Language:       params.Language,
		Status:         params.StatusFilter(),
		GenreA:         params.GenreA,
		GenreB:         params.GenreB,
		WithoutGenre:   params.WithoutGenre,
		Tag:            strings.TrimSpace(params.Tag),
		Characters:     params.Characters,
		Pairing:        params.Pairing,
		PairingKind:    params.PairingKindFilter(),
		MainPairing:    params.MainPairing,
		WithoutChars:   params.WithoutCharacters,
		WithoutPairing: params.WithoutPairing,
		MinWords:       minWords,
		MaxWords:       maxWords,
		UpdatedSince:   params.UpdatedSince(s.now()),
		Search:         params.Search,
		Sort:           params.Sort,
		Ascending:      params.Ascending,
		WithFacets:     params.WithFacets,
		ExcludeUserIDs: blockedIDs,
		Limit:          params.Limit,
		Offset:         params.Offset,
	}

	return filter, nil
}

func (s *service) ListFanfics(ctx context.Context, reader spec.Reader, params fanficparams.ListParams) (*dto.FanficListResponse, error) {
	filter, err := s.listFilter(ctx, reader, params)
	if err != nil {
		return nil, err
	}

	capped := false
	if query := strings.TrimSpace(params.Query); query != "" {
		filter.IDs, capped, err = s.matchingStoryIDs(ctx, query, filter)
		if err != nil {
			return nil, err
		}
		if len(filter.IDs) == 0 {
			return emptyFanficList(params), nil
		}
	}

	filter.CountCap = storySearchLimit

	rows, total, facets, err := s.fanficRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	if total > storySearchLimit {
		total = storySearchLimit
		capped = true
	}

	list, err := s.buildFanficList(ctx, reader.ID, rows, total, params.Limit, params.Offset)
	if err != nil {
		return nil, err
	}
	list.TotalCapped = capped

	if params.WithFacets {
		list.Facets = emptyFacets()
		if facets != nil {
			list.Facets = facets.ToResponse()
		}
	}

	if params.WithHidden {
		hidden, err := s.hiddenCount(ctx, filter, params.Rating)
		if err != nil {
			return nil, err
		}

		list.HiddenCount = min(hidden, storySearchLimit)
		list.HiddenCapped = hidden > storySearchLimit
	}

	return list, nil
}

func onlyRatingFiltered(f spec.FanficListFilter) bool {
	noCharacters := !slices.ContainsFunc(f.Characters[:], func(id *uuid.UUID) bool { return id != nil }) &&
		!slices.ContainsFunc(f.WithoutChars[:], func(id *uuid.UUID) bool { return id != nil })

	return f.CategoryID != nil && noCharacters && f.Language == "" && f.Status == "" && f.GenreA == "" && f.GenreB == "" &&
		f.WithoutGenre == "" && f.Tag == "" && f.MinWords == 0 && f.MaxWords == 0 && f.UpdatedSince == nil &&
		f.Search == "" && len(f.IDs) == 0 && len(f.ExcludeUserIDs) == 0 && len(f.Reader.Languages) == 0
}

func (s *service) hiddenCount(ctx context.Context, filter spec.FanficListFilter, rating string) (int, error) {
	if rating == fanficparams.RatingAll && !filter.Reader.HidesMature && len(filter.Reader.Languages) == 0 {
		return 0, nil
	}

	if rating != fanficparams.RatingGeneralTeen || !onlyRatingFiltered(filter) {
		return s.fanficRepo.CountHidden(ctx, filter)
	}

	counts, err := s.categoryRepo.GetStoryCounts(ctx, *filter.CategoryID)
	if err != nil {
		return 0, err
	}
	if counts == nil {
		return 0, nil
	}

	if filter.Reader.SignedIn() {
		return counts.MatureStories + counts.NotRatedStories, nil
	}

	return counts.MaturePublicStories + counts.NotRatedPublicStories, nil
}

func (s *service) matchingStoryIDs(ctx context.Context, query string, filter spec.FanficListFilter) ([]uuid.UUID, bool, error) {
	results, err := s.searchRepo.QuickSearch(ctx, spec.QuickSearchQuery{
		ViewerID:       filter.Reader.ID,
		Language:       filter.Language,
		Languages:      filter.Reader.Languages,
		ExcludeUserIDs: filter.ExcludeUserIDs,
		SignedIn:       filter.Reader.SignedIn(),
		Adult:          true,
		Query:          query,
		Types:          []model.SearchEntityType{model.SearchEntityFanfic},
		PerTypeLimit:   storySearchLimit + 1,
	})
	if err != nil {
		return nil, false, fmt.Errorf("search stories: %w", err)
	}

	capped := len(results) > storySearchLimit
	if capped {
		results = results[:storySearchLimit]
	}

	ids := make([]uuid.UUID, 0, len(results))
	for _, result := range results {
		id, err := uuid.Parse(result.ID)
		if err != nil {
			return nil, false, fmt.Errorf("search result id: %w", err)
		}
		ids = append(ids, id)
	}

	return ids, capped, nil
}

func emptyFanficList(params fanficparams.ListParams) *dto.FanficListResponse {
	list := &dto.FanficListResponse{Fanfics: []dto.FanficResponse{}, Limit: params.Limit, Offset: params.Offset}
	if params.WithFacets {
		list.Facets = emptyFacets()
	}

	return list
}

func emptyFacets() *dto.FanficFacets {
	return &dto.FanficFacets{
		Language:      map[string]int{},
		Rating:        map[string]int{},
		Status:        map[string]int{},
		Genre:         map[string]int{},
		Category:      map[string]int{},
		CategoryNames: map[string]string{},
		Length:        map[string]int{},
	}
}

func (s *service) ListFanficsByAuthor(ctx context.Context, authorID uuid.UUID, reader spec.Reader, query dto.AuthorFanficsQuery, page bounds.Page) (*dto.FanficListResponse, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	filter := spec.FanficListFilter{
		Reader:           reader,
		IncludeOwnDrafts: authorID == reader.ID,
		AuthorID:         &authorID,
		Search:           query.Search,
		Ratings:          fanficparams.ListParams{Rating: "all"}.Ratings(),
		Sort:             authorSort(query.Sort),
		Ascending:        query.Ascending,
		ExcludeUserIDs:   blockedIDs,
		Limit:            page.Limit(),
		Offset:           page.Offset(),
	}

	rows, total, _, err := s.fanficRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	list, err := s.buildFanficList(ctx, reader.ID, rows, total, page.Limit(), page.Offset())
	if err != nil {
		return nil, err
	}

	list.HiddenCount, err = s.fanficRepo.CountHidden(ctx, filter)
	if err != nil {
		return nil, err
	}

	return list, nil
}

func authorSort(raw string) string {
	switch raw {
	case fanficparams.SortUpdated:
		return raw
	default:
		return fanficparams.SortProfile
	}
}

func (s *service) idsFilter(ctx context.Context, reader spec.Reader, ids []uuid.UUID) (spec.FanficListFilter, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return spec.FanficListFilter{}, fmt.Errorf("blocked users: %w", err)
	}

	return spec.FanficListFilter{
		Reader:           reader,
		IncludeOwnDrafts: true,
		Ratings:          fanficparams.ListParams{Rating: "all"}.Ratings(),
		Sort:             fanficparams.SortUpdated,
		KeepUnlisted:     true,
		ExcludeUserIDs:   blockedIDs,
		IDs:              ids,
		Limit:            len(ids),
	}, nil
}

func (s *service) CountHiddenByIDs(ctx context.Context, reader spec.Reader, ids []uuid.UUID) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	filter, err := s.idsFilter(ctx, reader, ids)
	if err != nil {
		return 0, err
	}

	return s.fanficRepo.CountHidden(ctx, filter)
}

func (s *service) ListFanficsByIDs(ctx context.Context, reader spec.Reader, ids []uuid.UUID) ([]dto.FanficResponse, error) {
	if len(ids) == 0 {
		return []dto.FanficResponse{}, nil
	}

	filter, err := s.idsFilter(ctx, reader, ids)
	if err != nil {
		return nil, err
	}

	rows, _, _, err := s.fanficRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	list, err := s.buildFanficList(ctx, reader.ID, rows, len(rows), len(ids), 0)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]dto.FanficResponse, len(list.Fanfics))
	for _, fanfic := range list.Fanfics {
		byID[fanfic.ID] = fanfic
	}

	ordered := make([]dto.FanficResponse, 0, len(ids))
	for _, id := range ids {
		if fanfic, ok := byID[id]; ok {
			ordered = append(ordered, fanfic)
		}
	}

	return ordered, nil
}

func (s *service) buildFanficList(ctx context.Context, viewerID uuid.UUID, rows []model.FanficSummary, total, limit, offset int) (*dto.FanficListResponse, error) {
	fanficIDs := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		fanficIDs[i] = r.ID
	}

	batch, err := s.fanficRepo.GetRelationsBatch(ctx, fanficIDs)
	if err != nil {
		return nil, fmt.Errorf("fanfic relations: %w", err)
	}

	fanfics := make([]dto.FanficResponse, len(rows))
	for i, r := range rows {
		fanfics[i] = r.ToResponse(batch.For(r.ID))
		if r.Anonymous && s.seesAnonymousWriter(ctx, r.Author.ID, viewerID) {
			fanfics[i].Author = r.AuthorResponse()
		}
	}

	return &dto.FanficListResponse{
		Fanfics: fanfics,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	}, nil
}
