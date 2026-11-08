package model

import (
	"fmt"
	"strings"
	"time"
)

type (
	SearchEntityType string

	SearchSource struct {
		Type            SearchEntityType
		From            string
		AuthorJoin      string
		ParentJoin      string
		IDExpr          string
		TitleExpr       string
		SearchVector    string
		CreatedAt       string
		ParentIDExpr    string
		ParentTitleExpr string
		ExtraWhere      string
		TrigramOnTitle  bool
		TrigramExprs    []string
		ExactExpr       string
	}

	SearchResult struct {
		EntityType        SearchEntityType
		ID                string
		ParentID          *string
		ParentTitle       *string
		Title             string
		AuthorUsername    string
		AuthorDisplayName string
		CreatedAt         time.Time
		Rank              float64
		Exact             bool
	}
)

const (
	SearchEntityFanfic    SearchEntityType = "fanfic"
	SearchEntityFandom    SearchEntityType = "fandom"
	SearchEntityUniverse  SearchEntityType = "universe"
	SearchEntityCharacter SearchEntityType = "character"
	SearchEntityUser      SearchEntityType = "user"
	SearchEntityTitle     SearchEntityType = "title"

	storyVisibility = "f.status <> 'draft' AND (f.visibility = 'public' OR q.signed_in) AND (f.rating NOT IN ('mature', 'explicit') OR q.adult)"
	storyAuthorJoin = "JOIN users u ON u.id = f.user_id"
	characterParent = "JOIN categories pc ON pc.id = ch.category_id"
	fandomParent    = "JOIN media_types mt ON mt.slug = c.media_type"
	noFandomNamed   = `NOT EXISTS (SELECT 1 FROM categories nc
		WHERE nc.kind = 'media' AND nc.merged_into IS NULL AND nc.media_type = t.media_type
		  AND (nc.name = t.title::citext OR (t.title_en <> '' AND nc.name = t.title_en::citext)
		       OR EXISTS (SELECT 1 FROM category_aliases na
		                  WHERE na.category_id = nc.id AND (na.alias = t.title::citext OR (t.title_en <> '' AND na.alias = t.title_en::citext)))))`
)

func SearchSources() []SearchSource {
	return []SearchSource{
		{
			Type:           SearchEntityFanfic,
			From:           "fanfics f",
			AuthorJoin:     storyAuthorJoin,
			IDExpr:         "f.id::text",
			TitleExpr:      "f.title",
			SearchVector:   "f.search_vector",
			CreatedAt:      "f.created_at",
			ExtraWhere:     storyVisibility,
			TrigramOnTitle: true,
			TrigramExprs:   []string{"f.summary"},
		},
		{
			Type:         SearchEntityFanfic,
			From:         "fanfic_tags tg JOIN fanfics f ON f.id = tg.fanfic_id",
			AuthorJoin:   storyAuthorJoin,
			IDExpr:       "f.id::text",
			TitleExpr:    "f.title",
			SearchVector: "tg.search_vector",
			CreatedAt:    "f.created_at",
			ExtraWhere:   storyVisibility,
		},
		{
			Type:            SearchEntityFandom,
			From:            "categories c",
			ParentJoin:      fandomParent,
			IDExpr:          "c.id::text",
			TitleExpr:       "c.name::text",
			SearchVector:    "c.search_vector",
			CreatedAt:       "c.created_at",
			ParentIDExpr:    "mt.slug",
			ParentTitleExpr: "mt.name",
			ExtraWhere:      "c.kind = 'media' AND c.merged_into IS NULL",
			TrigramOnTitle:  true,
			ExactExpr:       "c.name = q.qstr::citext",
		},
		{
			Type:            SearchEntityFandom,
			From:            "category_aliases ca JOIN categories c ON c.id = ca.category_id",
			ParentJoin:      fandomParent,
			IDExpr:          "c.id::text",
			TitleExpr:       "c.name::text",
			SearchVector:    "ca.search_vector",
			CreatedAt:       "c.created_at",
			ParentIDExpr:    "mt.slug",
			ParentTitleExpr: "mt.name",
			ExtraWhere:      "c.kind = 'media' AND c.merged_into IS NULL",
			TrigramExprs:    []string{"ca.alias::text"},
			ExactExpr:       "ca.alias = q.qstr::citext",
		},
		{
			Type:           SearchEntityUniverse,
			From:           "categories c",
			AuthorJoin:     "JOIN universes un ON un.id = c.universe_id JOIN users u ON u.id = un.owner_id",
			IDExpr:         "c.id::text",
			TitleExpr:      "c.name::text",
			SearchVector:   "c.search_vector",
			CreatedAt:      "c.created_at",
			ExtraWhere:     "c.kind = 'universe' AND c.merged_into IS NULL",
			TrigramOnTitle: true,
		},
		{
			Type:            SearchEntityCharacter,
			From:            "characters ch",
			ParentJoin:      characterParent,
			IDExpr:          "ch.id::text",
			TitleExpr:       "ch.name::text",
			SearchVector:    "ch.search_vector",
			CreatedAt:       "ch.created_at",
			ParentIDExpr:    "pc.id::text",
			ParentTitleExpr: "pc.name::text",
			ExtraWhere:      "ch.merged_into IS NULL",
			TrigramOnTitle:  true,
		},
		{
			Type:            SearchEntityCharacter,
			From:            "character_aliases cha JOIN characters ch ON ch.id = cha.character_id",
			ParentJoin:      characterParent,
			IDExpr:          "ch.id::text",
			TitleExpr:       "ch.name::text",
			SearchVector:    "cha.search_vector",
			CreatedAt:       "ch.created_at",
			ParentIDExpr:    "pc.id::text",
			ParentTitleExpr: "pc.name::text",
			ExtraWhere:      "ch.merged_into IS NULL",
			TrigramExprs:    []string{"cha.alias::text"},
		},
		{
			Type:         SearchEntityUser,
			From:         "users member",
			AuthorJoin:   "JOIN users u ON u.id = member.id",
			IDExpr:       "member.id::text",
			TitleExpr:    "COALESCE(NULLIF(member.display_name, ''), member.username)",
			SearchVector: "member.search_vector",
			CreatedAt:    "member.created_at",
			TrigramExprs: []string{"member.username", "member.display_name"},
		},
		{
			Type:            SearchEntityTitle,
			From:            "external_titles t",
			IDExpr:          "t.kind || ':' || t.external_id",
			TitleExpr:       "COALESCE(NULLIF(t.title_en, ''), t.title)",
			SearchVector:    "t.search_vector",
			CreatedAt:       "t.listed_at",
			ParentIDExpr:    "t.kind",
			ParentTitleExpr: "initcap(t.kind)",
			ExtraWhere:      "t.from_list AND t.category_id IS NULL AND " + noFandomNamed,
			TrigramOnTitle:  true,
			TrigramExprs:    []string{"t.title"},
		},
	}
}

func (s SearchSource) BuildSubquery() string {
	parentIDExpr := s.ParentIDExpr
	if parentIDExpr == "" {
		parentIDExpr = "NULL::text"
	}

	parentTitleExpr := s.ParentTitleExpr
	if parentTitleExpr == "" {
		parentTitleExpr = "NULL::text"
	}

	unspacedVector := strings.TrimSuffix(s.SearchVector, "search_vector") + "unspaced_vector"

	var rankExpr strings.Builder
	rankExpr.WriteString("ts_rank_cd(" + s.SearchVector + ", q.tsq) + COALESCE(ts_rank_cd(" + unspacedVector + ", q.unspaced), 0) + COALESCE(similarity(q.qstr, " + s.TitleExpr + "), 0)")
	matchExpr := s.SearchVector + " @@ q.tsq OR " + unspacedVector + " @@ q.unspaced"

	trigramExprs := append([]string(nil), s.TrigramExprs...)
	if s.TrigramOnTitle {
		trigramExprs = append([]string{s.TitleExpr}, trigramExprs...)
	}

	similarities := make([]string, 0, len(trigramExprs))
	for _, expr := range trigramExprs {
		similarities = append(similarities, "COALESCE(word_similarity(q.qstr, "+expr+"), 0)")
		matchExpr += " OR q.qstr <% " + expr
	}
	if len(similarities) > 0 {
		rankExpr.WriteString(" + GREATEST(" + strings.Join(similarities, ", ") + ")")
	}
	matchExpr = "(" + matchExpr + ")"

	parts := []string{"FROM " + s.From}
	if s.ParentJoin != "" {
		parts = append(parts, s.ParentJoin)
	}

	authorUsername := "''"
	authorDisplayName := "''"
	var whereParts []string
	if s.AuthorJoin != "" {
		parts = append(parts, s.AuthorJoin)
		authorUsername = "u.username"
		authorDisplayName = "u.display_name"
		whereParts = append(whereParts, "(q.include_hidden OR (u.banned_at IS NULL AND u.locked_at IS NULL))")
	}
	parts = append(parts, "CROSS JOIN q")

	if s.ParentIDExpr != "" {
		whereParts = append(whereParts, "(cardinality(q.parents) = 0 OR "+s.ParentIDExpr+" = ANY(q.parents))")
	}
	if s.ExtraWhere != "" {
		whereParts = append(whereParts, s.ExtraWhere)
	}
	whereParts = append(whereParts, matchExpr)

	exactExpr := s.ExactExpr
	if exactExpr == "" {
		exactExpr = "FALSE"
	}

	return fmt.Sprintf(`SELECT '%s' AS entity_type, %s AS id, %s AS parent_id, %s AS parent_title,
               %s AS title, %s AS author_username, %s AS author_display_name,
               %s AS created_at,
               (%s)::float8 AS rank,
               (%s)::boolean AS exact
        %s
        WHERE %s`,
		s.Type, s.IDExpr, parentIDExpr, parentTitleExpr,
		s.TitleExpr, authorUsername, authorDisplayName,
		s.CreatedAt,
		rankExpr.String(),
		exactExpr,
		strings.Join(parts, "\n        "),
		strings.Join(whereParts, "\n          AND "),
	)
}
