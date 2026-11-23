package controllers

import (
	"slices"
	"strings"

	"fanfiction.moe/internal/bounds"
	ctrlutils "fanfiction.moe/internal/controllers/utils"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/search"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	searchPageLimit    = 20
	quickSearchPerType = 3
	maxSearchParent    = 2
)

func (s *Service) getAllSearchRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupSearch,
		s.setupQuickSearch,
	}
}

func (s *Service) setupSearch(r fiber.Router) {
	r.Get("/search", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.search)
}

func (s *Service) setupQuickSearch(r fiber.Router) {
	r.Get("/search/quick", s.optionalAuth(), s.RateLimiter.LimitReads(s.CrawlerChecker), s.quickSearch)
}

func (s *Service) search(ctx fiber.Ctx) error {
	query := strings.TrimSpace(ctx.Query("q"))
	if query == "" {
		return ctx.JSON(fiber.Map{"results": []fiber.Map{}})
	}

	scope := searchScope(ctx)
	page := ctrlutils.Page(ctx, searchPageLimit)
	results, err := s.SearchService.Search(ctx.Context(), query, s.publicTypes(ctx.Query("types")), scope, page)
	if err != nil {
		return ctrlutils.InternalError(ctx, "failed to search", err)
	}

	trace.SpanFromContext(ctx.Context()).SetAttributes(
		attribute.String("search.query", query),
		attribute.String("search.types", ctx.Query("types")),
		attribute.Int("search.returned", len(results)),
	)

	return ctx.JSON(fiber.Map{"results": searchResultsToResponse(results)})
}

func (s *Service) quickSearch(ctx fiber.Ctx) error {
	query := strings.TrimSpace(ctx.Query("q"))
	if query == "" {
		return ctx.JSON(fiber.Map{"results": []fiber.Map{}})
	}

	scope := searchScope(ctx)
	perType := bounds.NewPage(fiber.Query[int](ctx, "perType", quickSearchPerType), 0)
	results, err := s.SearchService.QuickSearch(ctx.Context(), query, s.publicTypes(ctx.Query("types")), scope, perType)
	if err != nil {
		return ctrlutils.InternalError(ctx, "failed to quick search", err)
	}

	trace.SpanFromContext(ctx.Context()).SetAttributes(
		attribute.String("search.query", query),
		attribute.String("search.types", ctx.Query("types")),
		attribute.Int("search.returned", len(results)),
	)

	return ctx.JSON(fiber.Map{"results": searchResultsToResponse(results)})
}

func searchScope(ctx fiber.Ctx) spec.SearchScope {
	viewerID, signedIn := ctrlutils.OptionalUserID(ctx)

	return spec.SearchScope{
		ViewerID:  viewerID,
		Language:  ctx.Query("language"),
		Languages: ctrlutils.Reader(ctx).Languages,
		SignedIn:  signedIn,
		Adult:     signedIn,
		Parents:   searchParents(ctx.Query("parents")),
	}
}

func searchParents(raw string) []string {
	parents := make([]string, 0, maxSearchParent)
	for part := range strings.SplitSeq(raw, ",") {
		if parent := strings.TrimSpace(part); parent != "" && len(parents) < maxSearchParent {
			parents = append(parents, parent)
		}
	}

	return parents
}

func (s *Service) publicTypes(raw string) []model.SearchEntityType {
	types := s.SearchService.ParseTypes(raw)
	if len(types) > 0 {
		return types
	}

	return slices.DeleteFunc(search.AllEntityTypes(), func(t model.SearchEntityType) bool {
		return t == model.SearchEntityUser || t == model.SearchEntityTitle
	})
}

func searchResultsToResponse(results []search.Result) []fiber.Map {
	out := make([]fiber.Map, len(results))
	for i, r := range results {
		out[i] = fiber.Map{
			"type":         string(r.EntityType),
			"id":           r.ID,
			"parent_id":    r.ParentID,
			"parent_title": r.ParentTitle,
			"title":        r.Title,
			"url":          r.URL,
			"author": fiber.Map{
				"username":     r.AuthorUsername,
				"display_name": r.AuthorDisplayName,
			},
			"created_at": r.CreatedAt,
			"exact":      r.Exact,
		}
		if r.Stories != nil {
			out[i]["story_count"] = r.Stories.StoryCount
			out[i]["hidden_count"] = r.Stories.HiddenCount
		}
	}
	return out
}
