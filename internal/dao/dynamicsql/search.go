package dynamicsql

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/lib/pq"
)

type (
	Search struct {
		db *sql.DB
	}

	SearchSource struct {
		Type             model.SearchEntityType
		From             string
		AuthorJoin       string
		AuthorHiddenWhen string
		ParentJoin       string
		IDExpr           string
		TitleExpr        string
		SearchVector     string
		CreatedAt        string
		ParentIDExpr     string
		ParentTitleExpr  string
		ExtraWhere       string
		TrigramOnTitle   bool
		TrigramExprs     []string
		BodyTrigramExprs []string
		NameMatch        string
		ExactExpr        string
		Popularity       string
		CandidateLimit   string
	}
)

const (
	storyCandidates  = "LIMIT 1001"
	preferIndexScans = "SET LOCAL enable_seqscan = off"
	computeOnce      = "OFFSET 0"

	searchCTE = `WITH q AS (
            SELECT websearch_to_tsquery('simple_unaccent', $1) ||
                   websearch_to_tsquery(COALESCE((SELECT l.search_config FROM languages l WHERE l.code = $2), 'simple_unaccent'::regconfig), $1) ||
                   to_tsquery('simple_unaccent', $7::text) AS tsq,
                   unspaced_query($1) AS unspaced,
                   $1 AS qstr,
                   $3::boolean AS signed_in,
                   $4::boolean AS adult,
                   $5::boolean AS include_hidden,
                   $6::text[] AS parents,
                   $8::uuid AS reader,
                   EXISTS (SELECT 1 FROM users hider WHERE hider.id = $8::uuid AND hider.hide_mature) AS hides_mature,
                   $9::text[] AS languages,
                   $10::uuid[] AS blocked
        ),
        best AS (
            SELECT DISTINCT ON (entity_type, id) *
            FROM (%s) results
            ORDER BY entity_type, id, ` + bestRowOrder + `
        )`

	bestRowOrder = "name_match DESC, GREATEST(shown_closeness, hidden_closeness) DESC, exact DESC, shown_closeness >= hidden_closeness DESC"

	searchColumns = `entity_type, id, parent_id, parent_title, title, author_username, author_display_name, created_at, exact`

	categoryStories  = "(SELECT counted.shown FROM category_stories(c.id, q.reader, q.hides_mature, q.languages, q.blocked) counted)"
	characterStories = `(SELECT COUNT(*) FROM fanfic_characters fc JOIN fanfics f ON f.id = fc.fanfic_id
		WHERE fc.character_id = ch.id
		  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, q.reader, TRUE, q.blocked)
		  AND story_listed(f.user_id, f.visibility, q.reader))`

	storyVisibility = "f.status <> 'draft' AND f.visibility <> 'unlisted' AND (f.visibility = 'public' OR q.signed_in) AND (f.rating NOT IN ('mature', 'explicit') OR q.adult) AND reader_sees_story(f.user_id, f.rating, f.language, q.reader, q.hides_mature, q.languages) AND (f.user_id = q.reader OR f.user_id <> ALL(q.blocked))"
	storyAuthorJoin = "JOIN users u ON u.id = f.user_id"
	storyAnonymous  = "f.anonymous AND f.user_id <> q.reader"
	characterParent = "LEFT JOIN categories pc ON pc.id = ch.category_id"
	fandomParent    = "JOIN media_types mt ON mt.slug = c.media_type"
	noFandomNamed   = `NOT EXISTS (SELECT 1 FROM categories nc
		WHERE nc.kind = 'media' AND nc.merged_into IS NULL AND nc.media_type = t.media_type AND nc.name = t.title::citext)
		  AND NOT EXISTS (SELECT 1 FROM categories nc
		WHERE nc.kind = 'media' AND nc.merged_into IS NULL AND nc.media_type = t.media_type AND nc.name = NULLIF(t.title_en, '')::citext)
		  AND NOT EXISTS (SELECT 1 FROM category_aliases na JOIN categories nc ON nc.id = na.category_id
		WHERE nc.kind = 'media' AND nc.merged_into IS NULL AND nc.media_type = t.media_type AND na.alias = t.title::citext)
		  AND NOT EXISTS (SELECT 1 FROM category_aliases na JOIN categories nc ON nc.id = na.category_id
		WHERE nc.kind = 'media' AND nc.merged_into IS NULL AND nc.media_type = t.media_type AND na.alias = NULLIF(t.title_en, '')::citext)`
)

func NewSearch(db *sql.DB) *Search {
	return &Search{db: db}
}

func SearchSources() []SearchSource {
	return []SearchSource{
		{
			Type:             model.SearchEntityFanfic,
			From:             "fanfics f",
			AuthorJoin:       storyAuthorJoin,
			AuthorHiddenWhen: storyAnonymous,
			IDExpr:           "f.id::text",
			TitleExpr:        "f.title",
			SearchVector:     "f.search_vector",
			CreatedAt:        "f.created_at",
			ExtraWhere:       storyVisibility,
			TrigramOnTitle:   true,
			BodyTrigramExprs: []string{"f.summary_text"},
			NameMatch:        "ts_filter(f.search_vector, '{a,c}') @@ q.tsq OR unspaced_vector(f.title) @@ q.unspaced OR q.qstr <% f.title",
			Popularity:       "f.view_count",
			CandidateLimit:   storyCandidates,
		},
		{
			Type:             model.SearchEntityFanfic,
			From:             "tags tg JOIN fanfic_tags ft ON ft.tag_id = tg.id JOIN fanfics f ON f.id = ft.fanfic_id",
			AuthorJoin:       storyAuthorJoin,
			AuthorHiddenWhen: storyAnonymous,
			IDExpr:           "f.id::text",
			TitleExpr:        "f.title",
			SearchVector:     "tg.search_vector",
			CreatedAt:        "f.created_at",
			ExtraWhere:       storyVisibility,
			NameMatch:        "FALSE",
			Popularity:       "f.view_count",
			CandidateLimit:   storyCandidates,
		},
		{
			Type:            model.SearchEntityFandom,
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
			Popularity:      categoryStories,
		},
		{
			Type:            model.SearchEntityFandom,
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
			Popularity:      categoryStories,
		},
		{
			Type:           model.SearchEntityUniverse,
			From:           "categories c",
			AuthorJoin:     "JOIN universes un ON un.id = c.universe_id JOIN users u ON u.id = un.owner_id",
			IDExpr:         "c.id::text",
			TitleExpr:      "c.name::text",
			SearchVector:   "c.search_vector",
			CreatedAt:      "c.created_at",
			ExtraWhere:     "c.kind = 'universe' AND c.merged_into IS NULL AND un.deleted_at IS NULL",
			TrigramOnTitle: true,
			Popularity:     categoryStories,
		},
		{
			Type:            model.SearchEntityCharacter,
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
			Popularity:      characterStories,
		},
		{
			Type:            model.SearchEntityCharacter,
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
			Popularity:      characterStories,
		},
		{
			Type:           model.SearchEntityUser,
			From:           "users member LEFT JOIN user_follower_counts followers ON followers.user_id = member.id",
			AuthorJoin:     "JOIN users u ON u.id = member.id",
			IDExpr:         "member.id::text",
			TitleExpr:      "COALESCE(NULLIF(member.display_name, ''), member.username)",
			SearchVector:   "member.search_vector",
			CreatedAt:      "member.created_at",
			TrigramExprs:   []string{"member.username", "member.display_name"},
			Popularity:     "COALESCE(followers.follower_count, 0)",
			CandidateLimit: storyCandidates,
		},
		{
			Type:            model.SearchEntityTitle,
			From:            "external_titles t LEFT JOIN external_popularity_ranks pr ON pr.kind = t.kind AND pr.popularity = t.popularity",
			IDExpr:          "t.kind || ':' || t.external_id",
			TitleExpr:       "COALESCE(NULLIF(t.title_en, ''), t.title)",
			SearchVector:    "t.search_vector",
			CreatedAt:       "t.listed_at",
			ParentIDExpr:    "t.media_type",
			ParentTitleExpr: "initcap(t.kind)",
			ExtraWhere:      "t.from_list AND t.category_id IS NULL AND " + noFandomNamed,
			TrigramOnTitle:  true,
			TrigramExprs:    []string{"t.title"},
			ExactExpr:       "t.title::citext = q.qstr::citext OR t.title_en::citext = q.qstr::citext",
			Popularity:      "COALESCE(pr.list_rank, 0)",
		},
		{
			Type:           model.SearchEntityAnnouncement,
			From:           "announcements a",
			IDExpr:         "a.id::text",
			TitleExpr:      "a.title",
			SearchVector:   "a.search_vector",
			CreatedAt:      "a.created_at",
			TrigramOnTitle: true,
			NameMatch:      "ts_filter(a.search_vector, '{a}') @@ q.tsq OR unspaced_vector(a.title) @@ q.unspaced OR q.qstr <% a.title",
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

	nameExprs := append([]string(nil), s.TrigramExprs...)
	if s.TrigramOnTitle {
		nameExprs = append([]string{s.TitleExpr}, nameExprs...)
	}

	matchExpr := s.SearchVector + " @@ q.tsq OR " + unspacedVector + " @@ q.unspaced"
	for _, expr := range append(slices.Clone(nameExprs), s.BodyTrigramExprs...) {
		matchExpr += " OR q.qstr <% " + expr
	}
	matchExpr = "(" + matchExpr + ")"

	nameMatch := "TRUE"
	if s.NameMatch != "" {
		nameMatch = "COALESCE(" + s.NameMatch + ", FALSE)"
	}

	shownCloseness := "0"
	hiddenCloseness := "0"
	if len(nameExprs) > 0 {
		similarities := []string{"COALESCE(word_similarity(q.qstr, " + nameExprs[0] + "), 0)"}
		for _, expr := range nameExprs[1:] {
			similarities = append(similarities, "CASE WHEN "+expr+" = "+nameExprs[0]+" THEN 0 ELSE COALESCE(word_similarity(q.qstr, "+expr+"), 0) END")
		}

		hidden := similarities
		if s.TrigramOnTitle {
			shownCloseness = "CASE WHEN " + nameMatch + " THEN " + similarities[0] + " ELSE 0 END"
			hidden = similarities[1:]
		}
		if len(hidden) > 0 {
			hiddenCloseness = "CASE WHEN " + nameMatch + " THEN GREATEST(" + strings.Join(hidden, ", ") + ") ELSE 0 END"
		}
	}

	popularity := s.Popularity
	if popularity == "" {
		popularity = "0"
	}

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
		if s.AuthorHiddenWhen != "" {
			authorUsername = "CASE WHEN " + s.AuthorHiddenWhen + " THEN '' ELSE u.username END"
			authorDisplayName = "CASE WHEN " + s.AuthorHiddenWhen + " THEN '' ELSE u.display_name END"
		}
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
               (%s)::boolean AS name_match,
               (%s)::float8 AS shown_closeness,
               (%s)::float8 AS hidden_closeness,
               (%s)::boolean AS exact,
               (%s)::float8 AS popularity
        %s
        WHERE %s
        %s
        %s`,
		s.Type, s.IDExpr, parentIDExpr, parentTitleExpr,
		s.TitleExpr, authorUsername, authorDisplayName,
		s.CreatedAt,
		nameMatch,
		shownCloseness,
		hiddenCloseness,
		exactExpr,
		popularity,
		strings.Join(parts, "\n        "),
		strings.Join(whereParts, "\n          AND "),
		s.CandidateLimit,
		computeOnce,
	)
}

func searchCTEFor(srcs []SearchSource) string {
	subqueries := make([]string, len(srcs))
	for i, src := range srcs {
		subqueries[i] = "(" + src.BuildSubquery() + ")"
	}

	return fmt.Sprintf(searchCTE, strings.Join(subqueries, "\nUNION ALL\n"))
}

func topOfEachSource(srcs []SearchSource, order string, limit string) string {
	subqueries := make([]string, len(srcs))
	for i, src := range srcs {
		subquery := src.BuildSubquery()
		if tableAlias(src.SearchVector) != tableAlias(src.IDExpr) {
			subquery = "SELECT DISTINCT ON (id) * FROM (" + subquery + ") repeated ORDER BY id, " + bestRowOrder
		}
		subqueries[i] = fmt.Sprintf("(SELECT * FROM (%s) sub ORDER BY %s LIMIT %s)", subquery, order, limit)
	}

	return fmt.Sprintf(searchCTE, strings.Join(subqueries, "\nUNION ALL\n"))
}

func tableAlias(expr string) string {
	alias, _, _ := strings.Cut(expr, ".")

	return alias
}

func searchOrder() string {
	var kinds []string
	for _, src := range SearchSources() {
		kind := "'" + string(src.Type) + "'"
		if !slices.Contains(kinds, kind) {
			kinds = append(kinds, kind)
		}
	}

	return bestRowOrder + ", array_position(ARRAY[" + strings.Join(kinds, ", ") + "], entity_type), popularity DESC, created_at DESC"
}

func (r *Search) Search(ctx context.Context, s spec.SearchQuery, tx ...*sql.Tx) ([]model.SearchResult, error) {
	srcs := sourcesOf(s.Types)
	if len(srcs) == 0 {
		return nil, nil
	}

	order := searchOrder()
	dataSQL := fmt.Sprintf(`%s
        SELECT %s FROM best
        ORDER BY %s
        LIMIT $11 OFFSET $12`, topOfEachSource(srcs, order, "$11::int + $12::int"), searchColumns, order)

	var results []model.SearchResult

	err := r.withIndexScans(ctx, tx, func(inner db.DBTX) error {
		rows, err := inner.QueryContext(ctx, dataSQL, append(scopeArgs(s.Query, s.SearchScope), s.Limit, s.Offset)...)
		if err != nil {
			return fmt.Errorf("search query: %w", err)
		}
		defer rows.Close()

		results, err = scanSearchRows(rows, s.Limit)

		return err
	})
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *Search) Count(ctx context.Context, s spec.SearchQuery, tx ...*sql.Tx) (int, error) {
	srcs := sourcesOf(s.Types)
	if len(srcs) == 0 {
		return 0, nil
	}

	var total int

	err := r.withIndexScans(ctx, tx, func(inner db.DBTX) error {
		if err := inner.QueryRowContext(ctx, searchCTEFor(srcs)+"\nSELECT COUNT(*) FROM best", scopeArgs(s.Query, s.SearchScope)...).Scan(&total); err != nil {
			return fmt.Errorf("search count: %w", err)
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (r *Search) withIndexScans(ctx context.Context, tx []*sql.Tx, run func(inner db.DBTX) error) error {
	return db.WithTx(ctx, r.db, tx, func(inner *sql.Tx) error {
		if _, err := inner.ExecContext(ctx, preferIndexScans); err != nil {
			return fmt.Errorf("prefer index scans: %w", err)
		}

		return run(inner)
	})
}

func (r *Search) QuickSearch(ctx context.Context, s spec.QuickSearchQuery, tx ...*sql.Tx) ([]model.SearchResult, error) {
	srcs := sourcesOf(s.Types)
	if len(srcs) == 0 {
		return nil, nil
	}

	order := searchOrder()
	sqlStr := fmt.Sprintf(`%s
        SELECT %s FROM best
        ORDER BY %s`, topOfEachSource(srcs, order, strconv.Itoa(s.PerTypeLimit)), searchColumns, order)

	var results []model.SearchResult

	err := r.withIndexScans(ctx, tx, func(inner db.DBTX) error {
		rows, err := inner.QueryContext(ctx, sqlStr, scopeArgs(s.Query, s.SearchScope)...)
		if err != nil {
			return fmt.Errorf("quick search: %w", err)
		}
		defer rows.Close()

		results, err = scanSearchRows(rows, s.PerTypeLimit*len(srcs))

		return err
	})
	if err != nil {
		return nil, err
	}

	return results, nil
}

func sourcesOf(types []model.SearchEntityType) []SearchSource {
	all := SearchSources()
	if len(types) == 0 {
		return all
	}

	out := make([]SearchSource, 0, len(all))
	for _, src := range all {
		if slices.Contains(types, src.Type) {
			out = append(out, src)
		}
	}

	return out
}

func scopeArgs(query string, scope spec.SearchScope) []any {
	parents := scope.Parents
	if parents == nil {
		parents = []string{}
	}

	languages := scope.Languages
	if languages == nil {
		languages = []string{}
	}

	return []any{query, scope.Language, scope.SignedIn, scope.Adult, scope.IncludeHidden, pq.Array(parents), PrefixQuery(query), scope.ViewerID,
		pq.Array(languages), blockedAuthors(scope.ExcludeUserIDs)}
}

func PrefixQuery(query string) string {
	fields := strings.Fields(query)
	if len(fields) == 0 || strings.HasPrefix(fields[len(fields)-1], "-") {
		return ""
	}

	var terms []string
	for _, field := range fields {
		if strings.HasPrefix(field, "-") {
			continue
		}

		words := strings.FieldsFunc(field, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
		})
		for _, word := range words {
			terms = append(terms, "'"+word+"'")
		}
	}
	if len(terms) == 0 {
		return ""
	}

	terms[len(terms)-1] += ":*"

	return strings.Join(terms, " & ")
}

func scanSearchRows(rows *sql.Rows, capacity int) ([]model.SearchResult, error) {
	results := make([]model.SearchResult, 0, capacity)
	for rows.Next() {
		var r model.SearchResult
		if err := rows.Scan(&r.EntityType, &r.ID, &r.ParentID, &r.ParentTitle, &r.Title, &r.AuthorUsername, &r.AuthorDisplayName, &r.CreatedAt, &r.Exact); err != nil {
			return nil, fmt.Errorf("scan search row: %w", err)
		}
		results = append(results, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("search rows: %w", err)
	}

	return results, nil
}
