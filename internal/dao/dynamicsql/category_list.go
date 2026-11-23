package dynamicsql

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	CategoryList struct {
		db *sql.DB
	}
)

const (
	matchedCategories = `WITH matched AS (
    SELECT n.id FROM categories n
    WHERE n.search_vector @@ list_search_query(%[1]s::text, %[2]s::text)
       OR n.unspaced_vector @@ unspaced_query(%[1]s::text)
       OR %[1]s::text <%% n.name::text
    UNION
    SELECT a.category_id FROM category_aliases a
    WHERE a.search_vector @@ list_search_query(%[1]s::text, %[2]s::text)
       OR a.unspaced_vector @@ unspaced_query(%[1]s::text)
       OR %[1]s::text <%% a.alias::text
)
`

	categoryPageSQL = `%[1]sSELECT c.id, c.name::text, c.status, counted.shown, counted.hidden, c.follower_count
FROM %[2]s
CROSS JOIN LATERAL category_stories(c.id, %[3]s, %[4]s, %[5]s::text[], %[6]s::uuid[]) counted
WHERE c.kind = 'media' AND c.media_type = $1 AND c.merged_into IS NULL AND counted.shown + counted.hidden > 0%[7]s
ORDER BY %[8]s
LIMIT %[9]s OFFSET %[10]s`
)

func NewCategoryList(db *sql.DB) *CategoryList {
	return &CategoryList{db: db}
}

func categoryOrder(s spec.MediaCategoryListing, stories string) string {
	way, opposite := "DESC", "ASC"
	if s.Ascending {
		way, opposite = "ASC", "DESC"
	}

	switch s.Sort {
	case spec.CategorySortName:
		return "c.name " + way
	case spec.CategorySortCreated:
		return fmt.Sprintf("c.created_at %[1]s, c.id %[1]s", way)
	case spec.CategorySortFollowers:
		return fmt.Sprintf("c.follower_count %s, c.name %s", way, opposite)
	default:
		return fmt.Sprintf("%s %s, c.name %s", stories, way, opposite)
	}
}

func (r *CategoryList) Page(ctx context.Context, s spec.MediaCategoryListing, tx ...*sql.Tx) ([]model.CategorySummary, error) {
	args := []any{s.MediaType}
	arg := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf("$%d", len(args))
	}

	with, from := "", "categories c"
	if s.Search != "" {
		with = fmt.Sprintf(matchedCategories, arg(s.Search), arg(PrefixQuery(s.Search)))
		from = "matched m JOIN categories c ON c.id = m.id"
	}

	letter := ""
	if s.Letter != "" {
		letter = "\n  AND c.first_letter = " + arg(s.Letter)
	}

	reader, hidesMature, languages, blocked := arg(s.Reader.ID), arg(s.Reader.HidesMature), arg(readerLanguages(s.Reader)), arg(blockedAuthors(s.ExcludeUserIDs))

	query := fmt.Sprintf(categoryPageSQL, with, from, reader, hidesMature, languages, blocked, letter, categoryOrder(s, "counted.shown"), arg(s.Limit), arg(s.Offset))

	rows, err := db.TxOrDB(r.db, tx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list categories by media type: %w", err)
	}
	defer rows.Close()

	categories := make([]model.CategorySummary, 0, s.Limit)
	for rows.Next() {
		var c model.CategorySummary
		if err := rows.Scan(&c.ID, &c.Name, &c.Status, &c.StoryCount, &c.HiddenCount, &c.FollowerCount); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}

		categories = append(categories, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("category rows: %w", err)
	}

	return categories, nil
}
