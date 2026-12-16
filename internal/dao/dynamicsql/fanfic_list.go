package dynamicsql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type (
	FanficList struct {
		db *sql.DB
	}

	fanficListQuery struct {
		from       string
		conditions []string
		args       []any
		sortTable  string
		sortID     string
	}
)

const (
	readerSeesStory = `reader_sees_story(f.user_id, f.rating, f.language, %s, %s, %s::text[])`
	storyReachable  = `story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, %s, %t, %s::uuid[])`
	storyListed     = `story_listed(f.user_id, f.visibility, %s)`

	storyColumns = `f.id, f.user_id, f.title, f.summary, f.rating, f.language, f.status, f.is_oneshot,
       f.visibility, f.anonymous, f.cover_image_url, f.cover_thumbnail_url, f.word_count, f.view_count, f.comment_count,
       f.kudos_count, f.bookmark_count, f.published_at, f.created_at, f.updated_at, f.edited_at, f.profile_position`

	storyPageSQL = `WITH page AS (
    SELECT %s
    FROM %s
    WHERE %s
    ORDER BY %s
    LIMIT %s OFFSET %s
)
SELECT f.id, f.user_id, f.title, f.summary, f.rating, f.language, f.status, f.is_oneshot,
       f.visibility, f.anonymous, f.cover_image_url, f.cover_thumbnail_url, f.word_count, f.view_count, f.comment_count,
       f.kudos_count, f.bookmark_count, f.published_at, f.created_at, f.updated_at, f.edited_at,
       u.username::text, u.display_name, u.avatar_url, COALESCE(r.role, '')::text,
       (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = f.id)::bigint,
       rp.chapter_number, rp.read_through, rp.updated_at
FROM page f
JOIN users u ON u.id = f.user_id
LEFT JOIN user_roles r ON r.user_id = u.id
LEFT JOIN fanfic_reading_progress rp ON rp.fanfic_id = f.id AND rp.user_id = %s
ORDER BY %s`

	storyFacetsSQL = `WITH matching AS MATERIALIZED (
    SELECT f.id, f.language, f.rating, f.status, f.word_count
    FROM %s
    WHERE %s
    ORDER BY %s
    %s
)
SELECT jsonb_build_object(
    'language', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
        SELECT m.language AS value, COUNT(*) AS n FROM matching m GROUP BY m.language) x),
    'rating', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
        SELECT m.rating AS value, COUNT(*) AS n FROM matching m GROUP BY m.rating) x),
    'status', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
        SELECT m.status AS value, COUNT(*) AS n FROM matching m GROUP BY m.status) x),
    'genre', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
        SELECT g.genre AS value, COUNT(*) AS n FROM matching m JOIN fanfic_genres g ON g.fanfic_id = m.id GROUP BY g.genre) x),
    'category', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
        SELECT fc.category_id::text AS value, COUNT(*) AS n FROM matching m JOIN fanfic_categories fc ON fc.fanfic_id = m.id GROUP BY fc.category_id) x),
    'category_names', (SELECT COALESCE(jsonb_object_agg(x.value, x.name), '{}'::jsonb) FROM (
        SELECT DISTINCT c.id::text AS value, c.name::text AS name FROM matching m
        JOIN fanfic_categories fc ON fc.fanfic_id = m.id
        JOIN categories c ON c.id = fc.category_id) x),
    'length', (SELECT jsonb_strip_nulls(jsonb_build_object(
        'under-1k', NULLIF(COUNT(*) FILTER (WHERE m.word_count < 1000), 0),
        'under-5k', NULLIF(COUNT(*) FILTER (WHERE m.word_count < 5000), 0),
        'over-5k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 5000), 0),
        'over-10k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 10000), 0),
        'over-30k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 30000), 0),
        'over-50k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 50000), 0),
        'over-100k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 100000), 0)
    )) FROM matching m)
)`

	characterIn   = `EXISTS (SELECT 1 FROM fanfic_characters c WHERE c.fanfic_id = f.id AND c.character_id = %s)`
	pairedInStory = `EXISTS (SELECT 1 FROM fanfic_pairing_characters pa
        JOIN fanfic_pairing_characters pb ON pb.fanfic_id = pa.fanfic_id AND pb.position = pa.position
        JOIN fanfic_pairings p ON p.fanfic_id = pa.fanfic_id AND p.position = pa.position
        WHERE pa.fanfic_id = f.id AND pa.character_id = %s AND pb.character_id = %s%s)`
)

func NewFanficList(db *sql.DB) *FanficList {
	return &FanficList{db: db}
}

func (q *fanficListQuery) arg(value any) string {
	q.args = append(q.args, value)

	return fmt.Sprintf("$%d", len(q.args))
}

func (q *fanficListQuery) where(condition string) {
	q.conditions = append(q.conditions, condition)
}

func (q *fanficListQuery) filter() string {
	return strings.Join(q.conditions, "\n      AND ")
}

func newFanficListQuery(f spec.FanficListFilter) *fanficListQuery {
	q := &fanficListQuery{from: "fanfics f", sortTable: "f", sortID: "f.id"}

	if f.CategoryID != nil && len(f.IDs) == 0 {
		q.from = "fanfic_categories fc JOIN fanfics f ON f.id = fc.fanfic_id"
		q.sortTable = "fc"
		q.sortID = "fc.fanfic_id"
		q.where("fc.category_id = " + q.arg(*f.CategoryID))
	}
	if f.CategoryID != nil && len(f.IDs) > 0 {
		q.where(fmt.Sprintf("EXISTS (SELECT 1 FROM fanfic_categories fc WHERE fc.fanfic_id = f.id AND fc.category_id = %s)", q.arg(*f.CategoryID)))
	}
	if f.NoFandom {
		q.where("f.catalogue_scopes = '{no-fandom}'")
	}

	q.addVisibility(f)
	q.addStoryFields(f)
	q.addCharacters(f)

	return q
}

func (q *fanficListQuery) readerSees(reader spec.Reader) string {
	return fmt.Sprintf(readerSeesStory, q.arg(reader.ID), q.arg(reader.HidesMature), q.arg(readerLanguages(reader)))
}

func readerLanguages(reader spec.Reader) any {
	languages := reader.Languages
	if languages == nil {
		languages = []string{}
	}

	return pq.Array(languages)
}

func blockedAuthors(ids []uuid.UUID) any {
	if ids == nil {
		ids = []uuid.UUID{}
	}

	return pq.Array(ids)
}

func (q *fanficListQuery) addVisibility(f spec.FanficListFilter) {
	q.where(fmt.Sprintf(storyReachable, q.arg(f.Reader.ID), f.IncludeOwnDrafts, q.arg(blockedAuthors(f.ExcludeUserIDs))))

	if !f.KeepUnlisted {
		q.where(fmt.Sprintf(storyListed, q.arg(f.Reader.ID)))
	}
}

func (q *fanficListQuery) addStoryFields(f spec.FanficListFilter) {
	shown := fmt.Sprintf("f.rating = ANY(%s::text[]) AND %s", q.arg(pq.Array(f.Ratings)), q.readerSees(f.Reader))
	if f.Hidden {
		shown = fmt.Sprintf("NOT (%s)", shown)
	}
	q.where(shown)

	if len(f.IDs) > 0 {
		q.where(fmt.Sprintf("f.id = ANY(%s::uuid[])", q.arg(pq.Array(f.IDs))))
	}
	if f.AuthorID != nil {
		q.where("f.user_id = " + q.arg(*f.AuthorID))
		q.where("(NOT f.anonymous OR f.user_id = " + q.arg(f.Reader.ID) + ")")
	}
	if f.Search != "" {
		search := q.arg(f.Search)
		q.where(fmt.Sprintf("(f.search_vector @@ list_search_query(%s::text, %s::text) OR f.unspaced_vector @@ unspaced_query(%s::text))", search, q.arg(PrefixQuery(f.Search)), search))
	}
	if f.Language != "" {
		q.where(q.sortTable + ".language = " + q.arg(f.Language))
	}
	if f.Status != "" {
		q.where("f.status = " + q.arg(f.Status))
	}
	if f.GenreA != "" {
		q.where(fmt.Sprintf("EXISTS (SELECT 1 FROM fanfic_genres g WHERE g.fanfic_id = f.id AND g.genre = %s)", q.arg(f.GenreA)))
	}
	if f.GenreB != "" {
		q.where(fmt.Sprintf("EXISTS (SELECT 1 FROM fanfic_genres g WHERE g.fanfic_id = f.id AND g.genre = %s)", q.arg(f.GenreB)))
	}
	if f.WithoutGenre != "" {
		q.where(fmt.Sprintf("NOT EXISTS (SELECT 1 FROM fanfic_genres g WHERE g.fanfic_id = f.id AND g.genre = %s)", q.arg(f.WithoutGenre)))
	}
	if f.Tag != "" {
		q.where(fmt.Sprintf("EXISTS (SELECT 1 FROM fanfic_tags t JOIN tags tg ON tg.id = t.tag_id WHERE t.fanfic_id = f.id AND tg.name = %s::citext)", q.arg(f.Tag)))
	}
	if f.MinWords > 0 {
		q.where(q.sortTable + ".word_count >= " + q.arg(f.MinWords))
	}
	if f.MaxWords > 0 {
		q.where(q.sortTable + ".word_count < " + q.arg(f.MaxWords))
	}
	if f.UpdatedSince != nil {
		q.where("f.updated_at >= " + q.arg(*f.UpdatedSince))
	}
}

func (q *fanficListQuery) addCharacters(f spec.FanficListFilter) {
	params := [4]string{}
	for i, character := range f.Characters {
		if character == nil {
			continue
		}

		params[i] = q.arg(*character)
		q.where(fmt.Sprintf(characterIn, params[i]))
	}

	if f.Pairing {
		var pairs [][2]string
		for _, pair := range [2][2]string{{params[0], params[1]}, {params[2], params[3]}} {
			if pair[0] != "" && pair[1] != "" {
				pairs = append(pairs, pair)
			}
		}

		which := ""
		if f.PairingKind != "" && len(pairs) > 0 {
			which += " AND p.kind = " + q.arg(string(f.PairingKind))
		}
		if f.MainPairing {
			which += " AND NOT p.side"
		}

		for _, pair := range pairs {
			q.where(fmt.Sprintf(pairedInStory, pair[0], pair[1], which))
		}
	}

	q.addWithoutCharacters(f)
}

func (q *fanficListQuery) addWithoutCharacters(f spec.FanficListFilter) {
	first, second := f.WithoutChars[0], f.WithoutChars[1]
	if f.WithoutPairing && first != nil && second != nil {
		q.where("NOT " + fmt.Sprintf(pairedInStory, q.arg(*first), q.arg(*second), ""))

		return
	}

	for _, character := range f.WithoutChars {
		if character != nil {
			q.where("NOT " + fmt.Sprintf(characterIn, q.arg(*character)))
		}
	}
}

func (q *fanficListQuery) order(f spec.FanficListFilter, table, id string) string {
	way, idWay, nulls := "DESC", "ASC", "NULLS LAST"
	if f.Ascending {
		way, idWay, nulls = "ASC", "DESC", "NULLS FIRST"
	}

	latest := fmt.Sprintf("%s.updated_at %s, %s %s", table, way, id, idWay)

	switch f.Sort {
	case "relevance":
		return fmt.Sprintf("array_position(%s::uuid[], %s), %s", q.arg(pq.Array(f.IDs)), id, latest)
	case "published":
		return fmt.Sprintf("%s.published_at %s %s, %s", table, way, nulls, latest)
	case "hits":
		return fmt.Sprintf("%s.view_count %s, %s", table, way, latest)
	case "words":
		return fmt.Sprintf("%s.word_count %s, %s", table, way, latest)
	case "profile":
		return fmt.Sprintf("%s.profile_position %s, %s %s", table, way, id, idWay)
	default:
		return latest
	}
}

func (r *FanficList) Page(ctx context.Context, f spec.FanficListFilter, tx ...*sql.Tx) ([]model.FanficSummary, error) {
	q := newFanficListQuery(f)
	inner := q.order(f, q.sortTable, q.sortID)
	limit := q.arg(f.Limit)
	offset := q.arg(f.Offset)
	reader := q.arg(f.Reader.ID)
	outer := q.order(f, "f", "f.id")

	rows, err := db.TxOrDB(r.db, tx).QueryContext(ctx, fmt.Sprintf(storyPageSQL, storyColumns, q.from, q.filter(), inner, limit, offset, reader, outer), q.args...)
	if err != nil {
		return nil, fmt.Errorf("list stories: %w", err)
	}
	defer rows.Close()

	stories := make([]model.FanficSummary, 0, f.Limit)
	for rows.Next() {
		var (
			s                        model.FanficSummary
			published, readAt        sql.NullTime
			created, updated, edited time.Time
			placed, readThrough      sql.NullInt64
		)

		if err := rows.Scan(
			&s.ID, &s.Author.ID, &s.Title, &s.Summary, &s.Rating, &s.Language, &s.Status, &s.IsOneshot,
			&s.Visibility, &s.Anonymous, &s.Cover.URL, &s.Cover.ThumbnailURL, &s.WordCount, &s.ViewCount, &s.CommentCount,
			&s.KudosCount, &s.BookmarkCount, &published, &created, &updated, &edited,
			&s.Author.Username, &s.Author.DisplayName, &s.Author.AvatarURL, &s.Author.Role, &s.ChapterCount,
			&placed, &readThrough, &readAt,
		); err != nil {
			return nil, fmt.Errorf("scan story: %w", err)
		}

		if published.Valid {
			at := published.Time.UTC().Format(time.RFC3339)
			s.PublishedAt = &at
		}
		s.CreatedAt = created.UTC().Format(time.RFC3339)
		s.UpdatedAt = updated.UTC().Format(time.RFC3339)
		s.EditedAt = edited.UTC().Format(time.RFC3339)

		if placed.Valid {
			s.Reading = &model.ReadingProgress{
				FanficID:      s.ID,
				ChapterNumber: int(placed.Int64),
				ReadThrough:   int(readThrough.Int64),
				UpdatedAt:     readAt.Time.UTC().Format(time.RFC3339),
			}
		}

		stories = append(stories, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("story rows: %w", err)
	}

	return stories, nil
}

func (r *FanficList) Count(ctx context.Context, f spec.FanficListFilter, tx ...*sql.Tx) (int, error) {
	q := newFanficListQuery(f)
	counted := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s", q.from, q.filter())
	if f.CountCap > 0 {
		counted = fmt.Sprintf("SELECT COUNT(*) FROM (SELECT 1 FROM %s WHERE %s LIMIT %s) capped", q.from, q.filter(), q.arg(f.CountCap+1))
	}

	var total int
	if err := db.TxOrDB(r.db, tx).QueryRowContext(ctx, counted, q.args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("count stories: %w", err)
	}

	return total, nil
}

func (r *FanficList) Facets(ctx context.Context, f spec.FanficListFilter, tx ...*sql.Tx) (json.RawMessage, error) {
	q := newFanficListQuery(f)
	order := q.order(f, q.sortTable, q.sortID)

	bound := ""
	if f.CountCap > 0 {
		bound = "LIMIT " + q.arg(f.CountCap)
	}

	var facets json.RawMessage
	if err := db.TxOrDB(r.db, tx).QueryRowContext(ctx, fmt.Sprintf(storyFacetsSQL, q.from, q.filter(), order, bound), q.args...).Scan(&facets); err != nil {
		return nil, fmt.Errorf("story facets: %w", err)
	}

	return facets, nil
}
