package params

import (
	"time"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
)

const (
	SortUpdated   = "updated"
	SortPublished = "published"
	SortHits      = "hits"
	SortWords     = "words"
	SortRelevance = "relevance"
	SortProfile   = "profile"

	RatingAll         = "all"
	RatingGeneralTeen = "general-teen"
)

var (
	ratingRanges = map[string][]string{
		RatingAll:         {"general", "teen", "mature", "explicit", "not_rated"},
		RatingGeneralTeen: {"general", "teen"},
		"general":         {"general"},
		"teen":            {"teen"},
		"mature":          {"mature"},
		"explicit":        {"explicit"},
		"mature-explicit": {"mature", "explicit"},
		"not_rated":       {"not_rated"},
	}

	lengthBuckets = map[string][2]int{
		"under-1k":  {0, 1000},
		"under-5k":  {0, 5000},
		"over-5k":   {5001, 0},
		"over-10k":  {10001, 0},
		"over-30k":  {30001, 0},
		"over-50k":  {50001, 0},
		"over-100k": {100001, 0},
	}

	timeRanges = map[string]time.Duration{
		"week":      7 * 24 * time.Hour,
		"month":     31 * 24 * time.Hour,
		"half-year": 183 * 24 * time.Hour,
		"year":      366 * 24 * time.Hour,
	}

	sorts = map[string]bool{
		SortUpdated:   true,
		SortPublished: true,
		SortHits:      true,
		SortWords:     true,
		SortRelevance: true,
	}
)

type (
	ListParams struct {
		Sort              string
		Ascending         bool
		Rating            string
		Time              string
		Length            string
		Status            string
		Language          string
		GenreA            string
		GenreB            string
		WithoutGenre      string
		Tag               string
		Query             string
		Search            string
		CategoryID        *uuid.UUID
		NoFandom          bool
		Characters        [4]*uuid.UUID
		Pairing           bool
		PairingKind       string
		MainPairing       bool
		WithoutCharacters [2]*uuid.UUID
		WithoutPairing    bool
		WithFacets        bool
		WithHidden        bool
		Limit             int
		Offset            int
	}
)

func NewListParams(filters ListParams, page bounds.Page) ListParams {
	if !sorts[filters.Sort] {
		filters.Sort = SortUpdated
	}

	if filters.Sort == SortRelevance && filters.Query == "" {
		filters.Sort = SortUpdated
	}

	if _, ok := ratingRanges[filters.Rating]; !ok {
		filters.Rating = RatingGeneralTeen
	}

	filters.Limit = page.Limit()
	filters.Offset = page.Offset()

	return filters
}

func (p ListParams) Ratings() []string {
	return ratingRanges[p.Rating]
}

func (p ListParams) WordRange() (int, int) {
	bucket := lengthBuckets[p.Length]

	return bucket[0], bucket[1]
}

func (p ListParams) UpdatedSince(now time.Time) *time.Time {
	window, ok := timeRanges[p.Time]
	if !ok {
		return nil
	}

	return new(now.Add(-window))
}

func (p ListParams) PairingKindFilter() model.PairingKind {
	kind := model.PairingKind(p.PairingKind)
	if !kind.Known() {
		return ""
	}

	return kind
}

func (p ListParams) StatusFilter() string {
	switch p.Status {
	case "complete":
		return "complete"
	case "in-progress":
		return "in_progress"
	default:
		return ""
	}
}
