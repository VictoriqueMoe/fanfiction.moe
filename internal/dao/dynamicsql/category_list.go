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

	categoryPageSQL = `%[1]sSELECT c.id, c.name::text, c.status, %[2]s::bigint, %[8]s::bigint, c.follower_count
FROM %[3]s
WHERE c.kind = 'media' AND c.media_type = $1 AND c.merged_into IS NULL AND %[2]s + %[8]s > 0%[4]s
ORDER BY %[5]s
LIMIT %[6]s OFFSET %[7]s`

	readerHidesMature = `EXISTS (SELECT 1 FROM users reader WHERE reader.id = %s AND reader.hide_mature)`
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

	stories, hidden := "c.public_story_count", "(c.mature_public_story_count + c.not_rated_public_story_count)"
	if s.SignedIn {
		hides := fmt.Sprintf(readerHidesMature, arg(s.ViewerID))
		stories = fmt.Sprintf("(CASE WHEN %s THEN c.story_count + c.not_rated_story_count ELSE c.story_count + c.mature_story_count + c.not_rated_story_count END)", hides)
		hidden = fmt.Sprintf("(CASE WHEN %s THEN c.mature_story_count ELSE 0 END)", hides)
	}

	query := fmt.Sprintf(categoryPageSQL, with, stories, from, letter, categoryOrder(s, stories), arg(s.Limit), arg(s.Offset), hidden)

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
