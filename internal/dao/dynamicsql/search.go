package dynamicsql

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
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
)

const (
	searchCTE = `WITH q AS (
            SELECT websearch_to_tsquery('simple_unaccent', $1) ||
                   websearch_to_tsquery(COALESCE((SELECT l.search_config FROM languages l WHERE l.code = $2), 'simple_unaccent'::regconfig), $1) ||
                   to_tsquery('simple_unaccent', $7::text) AS tsq,
                   unspaced_query($1) AS unspaced,
                   $1 AS qstr,
                   $3::boolean AS signed_in,
                   $4::boolean AS adult,
                   $5::boolean AS include_hidden,
                   $6::text[] AS parents
        ),
        best AS (
            SELECT DISTINCT ON (entity_type, id) *
            FROM (%s) results
            ORDER BY entity_type, id, exact DESC, rank DESC
        )`

	searchColumns = `entity_type, id, parent_id, parent_title, title, author_username, author_display_name, created_at, rank, exact`
)

func NewSearch(db *sql.DB) *Search {
	return &Search{db: db}
}

func (r *Search) Search(ctx context.Context, s spec.SearchQuery, tx ...*sql.Tx) ([]model.SearchResult, int, error) {
	srcs := sourcesOf(s.Types)
	if len(srcs) == 0 {
		return nil, 0, nil
	}

	subqueries := make([]string, len(srcs))
	for i, src := range srcs {
		subqueries[i] = src.BuildSubquery()
	}
	cte := fmt.Sprintf(searchCTE, strings.Join(subqueries, "\nUNION ALL\n"))
	args := scopeArgs(s.Query, s.SearchScope)

	var total int
	if err := db.TxOrDB(r.db, tx).QueryRowContext(ctx, cte+"\nSELECT COUNT(*) FROM best", args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("search count: %w", err)
	}

	dataSQL := fmt.Sprintf(`%s
        SELECT %s FROM best
        ORDER BY rank DESC, created_at DESC
        LIMIT $8 OFFSET $9`, cte, searchColumns)

	rows, err := db.TxOrDB(r.db, tx).QueryContext(ctx, dataSQL, append(args, s.Limit, s.Offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("search query: %w", err)
	}
	defer rows.Close()

	results, err := scanSearchRows(rows, s.Limit)
	if err != nil {
		return nil, 0, err
	}

	return results, total, nil
}

func (r *Search) QuickSearch(ctx context.Context, s spec.QuickSearchQuery, tx ...*sql.Tx) ([]model.SearchResult, error) {
	srcs := sourcesOf(s.Types)
	if len(srcs) == 0 {
		return nil, nil
	}

	subqueries := make([]string, len(srcs))
	for i, src := range srcs {
		subqueries[i] = fmt.Sprintf(`(SELECT * FROM (%s) sub ORDER BY rank DESC, created_at DESC LIMIT %d)`, src.BuildSubquery(), s.PerTypeLimit)
	}

	sqlStr := fmt.Sprintf(`%s
        SELECT %s FROM best
        ORDER BY rank DESC, created_at DESC`, fmt.Sprintf(searchCTE, strings.Join(subqueries, "\nUNION ALL\n")), searchColumns)

	rows, err := db.TxOrDB(r.db, tx).QueryContext(ctx, sqlStr, scopeArgs(s.Query, s.SearchScope)...)
	if err != nil {
		return nil, fmt.Errorf("quick search: %w", err)
	}
	defer rows.Close()

	return scanSearchRows(rows, s.PerTypeLimit*len(srcs))
}

func sourcesOf(types []model.SearchEntityType) []model.SearchSource {
	all := model.SearchSources()
	if len(types) == 0 {
		return all
	}

	out := make([]model.SearchSource, 0, len(all))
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

	return []any{query, scope.Language, scope.SignedIn, scope.Adult, scope.IncludeHidden, pq.Array(parents), PrefixQuery(query)}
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
		if err := rows.Scan(&r.EntityType, &r.ID, &r.ParentID, &r.ParentTitle, &r.Title, &r.AuthorUsername, &r.AuthorDisplayName, &r.CreatedAt, &r.Rank, &r.Exact); err != nil {
			return nil, fmt.Errorf("scan search row: %w", err)
		}
		results = append(results, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("search rows: %w", err)
	}

	return results, nil
}
