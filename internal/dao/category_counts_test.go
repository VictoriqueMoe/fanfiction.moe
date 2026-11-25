package dao_test

import (
	"bytes"
	"context"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type storyCounts struct {
	everyone int
	public   int
}

var aMember = spec.Reader{ID: uuid.MustParse("00000000-0000-0000-0000-00000000a11c")}

func (w storyWorld) counts(t *testing.T, category uuid.UUID) storyCounts {
	t.Helper()

	var got storyCounts
	err := w.repos.DB().QueryRowContext(context.Background(), `SELECT story_count, public_story_count FROM categories WHERE id = $1`, category).Scan(&got.everyone, &got.public)
	require.NoError(t, err)

	return got
}

func (w storyWorld) matureCounts(t *testing.T, category uuid.UUID) storyCounts {
	t.Helper()

	var got storyCounts
	err := w.repos.DB().QueryRowContext(context.Background(), `SELECT mature_story_count, mature_public_story_count FROM categories WHERE id = $1`, category).Scan(&got.everyone, &got.public)
	require.NoError(t, err)

	return got
}

func (w storyWorld) notRatedCounts(t *testing.T, category uuid.UUID) storyCounts {
	t.Helper()

	var got storyCounts
	err := w.repos.DB().QueryRowContext(context.Background(), `SELECT not_rated_story_count, not_rated_public_story_count FROM categories WHERE id = $1`, category).Scan(&got.everyone, &got.public)
	require.NoError(t, err)

	return got
}

func (w storyWorld) animeTotals(t *testing.T) (model.MediaType, model.MediaType) {
	t.Helper()

	member, err := w.repos.Category.GetMediaTypeTotals(context.Background(), spec.MediaTypeTotalsLookup{Slug: "anime", Reader: aMember})
	require.NoError(t, err)

	visitor, err := w.repos.Category.GetMediaTypeTotals(context.Background(), spec.MediaTypeTotalsLookup{Slug: "anime"})
	require.NoError(t, err)

	return *member, *visitor
}

func (w storyWorld) totalsAgreeWithARecount(t *testing.T) {
	t.Helper()

	var wrongTotals, wrongStories, wrongScopes int
	err := w.repos.DB().QueryRowContext(context.Background(), `
		WITH recount AS (
		    SELECT COALESCE(c.media_type, 'universe') AS scope,
		           SUM((c.merged_into IS NULL AND category_universe_live(c.universe_id)
		               AND (c.media_type IS NULL OR c.story_count + c.mature_story_count + c.not_rated_story_count > 0))::int) AS categories,
		           SUM((c.merged_into IS NULL AND category_universe_live(c.universe_id)
		               AND (c.media_type IS NULL OR c.public_story_count + c.mature_public_story_count + c.not_rated_public_story_count > 0))::int) AS public_categories
		    FROM categories c
		    GROUP BY 1
		), story_recount AS (
		    SELECT scope, f.language, SUM(t.story_count) AS stories, SUM(t.public_story_count) AS public_stories,
		           SUM(t.mature_story_count) AS mature, SUM(t.mature_public_story_count) AS mature_public,
		           SUM(t.not_rated_story_count) AS not_rated, SUM(t.not_rated_public_story_count) AS not_rated_public
		    FROM fanfics f
		    CROSS JOIN LATERAL unnest(story_scopes(f.id)) AS scope
		    CROSS JOIN LATERAL story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
		    GROUP BY scope, f.language
		)
		SELECT
		    (SELECT COUNT(*) FROM recount r FULL JOIN category_totals t ON t.scope = r.scope
		     WHERE COALESCE(r.categories, 0) <> COALESCE(t.category_count, 0)
		        OR COALESCE(r.public_categories, 0) <> COALESCE(t.public_category_count, 0)),
		    (SELECT COUNT(*) FROM story_recount r FULL JOIN catalogue_story_counts s ON s.scope = r.scope AND s.language = r.language
		     WHERE COALESCE(r.stories, 0) <> COALESCE(s.story_count, 0)
		        OR COALESCE(r.public_stories, 0) <> COALESCE(s.public_story_count, 0)
		        OR COALESCE(r.mature, 0) <> COALESCE(s.mature_story_count, 0)
		        OR COALESCE(r.mature_public, 0) <> COALESCE(s.mature_public_story_count, 0)
		        OR COALESCE(r.not_rated, 0) <> COALESCE(s.not_rated_story_count, 0)
		        OR COALESCE(r.not_rated_public, 0) <> COALESCE(s.not_rated_public_story_count, 0)),
		    (SELECT COUNT(*) FROM fanfics f WHERE f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id))`).Scan(&wrongTotals, &wrongStories, &wrongScopes)
	require.NoError(t, err)
	assert.Zero(t, wrongTotals, "stored catalogue fandom totals differ from a recount")
	assert.Zero(t, wrongStories, "stored catalogue story totals differ from a recount")
	assert.Zero(t, wrongScopes, "stories filed under the wrong kinds")
}

func (w storyWorld) exec(t *testing.T, query string, args ...any) {
	t.Helper()

	_, err := w.repos.DB().ExecContext(context.Background(), query, args...)
	require.NoError(t, err)
}

func TestCategoryCounts_FollowEveryChangeToAStory(t *testing.T) {
	draft := func(s *spec.NewFanfic) { s.Status = "draft" }
	membersOnly := func(s *spec.NewFanfic) { s.Visibility = "registered" }
	unlisted := func(s *spec.NewFanfic) { s.Visibility = "unlisted" }
	mature := func(s *spec.NewFanfic) { s.Rating = "mature" }
	notRated := func(s *spec.NewFanfic) { s.Rating = "not_rated" }

	tests := []struct {
		name     string
		edit     func(*spec.NewFanfic)
		when     func(t *testing.T, w storyWorld, story uuid.UUID)
		want     storyCounts
		mature   storyCounts
		notRated storyCounts
		other    storyCounts
	}{
		{name: "a published public story counts for everyone", want: storyCounts{1, 1}},
		{name: "a Not rated story counts only as Not rated", edit: notRated, notRated: storyCounts{1, 1}},
		{
			name: "rating a Not rated story Teen counts it",
			edit: notRated,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET rating = 'teen' WHERE id = $1`, story)
			},
			want: storyCounts{1, 1},
		},
		{
			name: "taking a story's rating away moves it to the Not rated count",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET rating = 'not_rated' WHERE id = $1`, story)
			},
			notRated: storyCounts{1, 1},
		},
		{
			name: "making a Not rated story members-only takes it off the public Not rated count",
			edit: notRated,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET visibility = 'registered' WHERE id = $1`, story)
			},
			notRated: storyCounts{1, 0},
		},
		{
			name: "deleting a Not rated story takes it off",
			edit: notRated,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfics WHERE id = $1`, story)
			},
		},
		{
			name: "moving a Not rated story to another fandom moves its count",
			edit: notRated,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfic_categories SET category_id = (SELECT id FROM categories WHERE name = 'Spice and Wolf') WHERE fanfic_id = $1`, story)
			},
		},
		{name: "a draft counts for nobody", edit: draft},
		{name: "a members-only story is hidden from the public count", edit: membersOnly, want: storyCounts{1, 0}},
		{name: "an unlisted story counts for nobody", edit: unlisted},
		{
			name: "listing an unlisted story counts it",
			edit: unlisted,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET visibility = 'public' WHERE id = $1`, story)
			},
			want: storyCounts{1, 1},
		},
		{
			name: "unlisting a story takes it off every count",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET visibility = 'unlisted' WHERE id = $1`, story)
			},
		},
		{name: "a story rated Mature counts only as Mature", edit: mature, mature: storyCounts{1, 1}},
		{
			name: "rating it Teen counts it",
			edit: mature,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET rating = 'teen' WHERE id = $1`, story)
			},
			want: storyCounts{1, 1},
		},
		{
			name: "rating it Explicit moves it to the Mature count",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET rating = 'explicit' WHERE id = $1`, story)
			},
			mature: storyCounts{1, 1},
		},
		{
			name: "making a Mature story members-only takes it off the public Mature count",
			edit: mature,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET visibility = 'registered' WHERE id = $1`, story)
			},
			mature: storyCounts{1, 0},
		},
		{
			name: "moving a Mature story to another fandom moves its count",
			edit: mature,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfic_categories SET category_id = (SELECT id FROM categories WHERE name = 'Spice and Wolf') WHERE fanfic_id = $1`, story)
			},
		},
		{
			name: "deleting a Mature story takes nothing off",
			edit: mature,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfics WHERE id = $1`, story)
			},
		},
		{
			name: "publishing a draft counts it",
			edit: draft,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET status = 'complete', published_at = NOW() WHERE id = $1`, story)
			},
			want: storyCounts{1, 1},
		},
		{
			name: "going back to a draft stops counting it",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET status = 'draft' WHERE id = $1`, story)
			},
		},
		{
			name: "finishing a story changes nothing",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET status = 'complete' WHERE id = $1`, story)
			},
			want: storyCounts{1, 1},
		},
		{
			name: "making it members-only takes it off the public count",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET visibility = 'registered' WHERE id = $1`, story)
			},
			want: storyCounts{1, 0},
		},
		{
			name: "deleting the story stops counting it",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfics WHERE id = $1`, story)
			},
		},
		{
			name: "deleting a draft takes nothing off",
			edit: draft,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfics WHERE id = $1`, story)
			},
		},
		{
			name: "taking it out of the fandom stops counting it",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfic_categories WHERE fanfic_id = $1`, story)
			},
		},
		{
			name: "moving it to another fandom moves the count",
			edit: membersOnly,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfic_categories SET category_id = (SELECT id FROM categories WHERE name = 'Spice and Wolf') WHERE fanfic_id = $1`, story)
			},
			other: storyCounts{1, 0},
		},
		{
			name: "changing only its position changes nothing",
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfic_categories SET position = 1 WHERE fanfic_id = $1`, story)
			},
			want: storyCounts{1, 1},
		},
	}

	shown := func(counts ...int) int {
		fandoms := 0
		for _, count := range counts {
			if count > 0 {
				fandoms++
			}
		}

		return fandoms
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			w := newStoryWorld(t)
			other := daotest.CreateCategory(t, w.repos, w.author, "Spice and Wolf")
			story := w.story(t, "The Grey Wolf", tc.edit)

			// when
			if tc.when != nil {
				tc.when(t, w, story)
			}

			// then the fandoms and the media type's totals agree
			assert.Equal(t, tc.want, w.counts(t, w.category))
			assert.Equal(t, tc.mature, w.matureCounts(t, w.category))
			assert.Equal(t, tc.notRated, w.notRatedCounts(t, w.category))
			assert.Equal(t, tc.other, w.counts(t, other))
			otherMature := w.matureCounts(t, other)
			otherNotRated := w.notRatedCounts(t, other)

			member, visitor := w.animeTotals(t)
			assert.Equal(t, tc.want.everyone+tc.mature.everyone+tc.notRated.everyone+tc.other.everyone+otherMature.everyone+otherNotRated.everyone, member.StoryCount)
			assert.Zero(t, member.HiddenCount)
			assert.Equal(t, tc.want.public+tc.other.public, visitor.StoryCount)
			assert.Equal(t, tc.mature.public+tc.notRated.public+otherMature.public+otherNotRated.public, visitor.HiddenCount)
			assert.Equal(t, shown(tc.want.everyone+tc.mature.everyone+tc.notRated.everyone, tc.other.everyone+otherMature.everyone+otherNotRated.everyone), member.CategoryCount)
			assert.Equal(t, shown(tc.want.public+tc.mature.public+tc.notRated.public, tc.other.public+otherMature.public+otherNotRated.public), visitor.CategoryCount)
			w.totalsAgreeWithARecount(t)
		})
	}
}

func TestCategoryTotals_ChangingAFandomsKindAndDeletingItThroughTheRepositoryKeepEveryTotalRight(t *testing.T) {
	// given a story in an anime fandom, tagged
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "The Grey Wolf", func(s *spec.NewFanfic) { s.Relations.Tags = []string{"Lamps"} })

	// when the fandom becomes a book fandom
	_, err := w.repos.Category.SetMediaType(ctx, spec.CategoryMediaTypeChange{ID: w.category, MediaType: "books"})
	require.NoError(t, err)

	// then the story moves to the Books drawer
	books, err := w.repos.Category.GetMediaTypeTotals(ctx, spec.MediaTypeTotalsLookup{Slug: "books", Reader: aMember})
	require.NoError(t, err)
	assert.Equal(t, 1, books.StoryCount)
	w.totalsAgreeWithARecount(t)

	// when the fandom is deleted
	require.NoError(t, w.repos.Category.Delete(ctx, w.category))

	// then the story has no fandom
	noFandom, err := w.repos.Category.CountWithoutFandom(ctx, spec.CatalogueCounts{Reader: aMember})
	require.NoError(t, err)
	assert.Equal(t, 1, noFandom.StoryCount)
	w.totalsAgreeWithARecount(t)
	w.tagCountsAgreeWithARecount(t)
}

func TestCounts_DeletingAReadersAccountTakesBackEverythingTheyCounted(t *testing.T) {
	// given a reader who follows the fandom and left kudos, a bookmark and comments on another writer's story
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "The Grey Wolf", nil)
	chapter := chapterOf(t, w, story, 1)
	reader := daotest.CreateUser(t, w.repos)
	w.exec(t, `INSERT INTO subscriptions (user_id, target_kind, target_id) VALUES ($1, 'fandom', $2)`, reader.ID, w.category)
	w.exec(t, `INSERT INTO kudos (fanfic_id, user_id) VALUES ($1, $2)`, story, reader.ID)
	w.exec(t, `INSERT INTO bookmarks (user_id, fanfic_id) VALUES ($1, $2)`, reader.ID, story)
	_, err := w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: story}, UserID: reader.ID, Body: "Lovely"})
	require.NoError(t, err)
	_, err = w.repos.Comment.CreateComment(ctx, spec.NewComment{Target: spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapter}, UserID: reader.ID, Body: "This chapter"})
	require.NoError(t, err)
	entry := audit.NewEntry{ActorID: reader.ID, Action: audit.ActionDeleteAccount, TargetType: audit.TargetUser, TargetID: reader.ID.String()}

	// when
	require.NoError(t, w.repos.User.RemoveAccount(ctx, spec.AccountDeletion{UserID: reader.ID, Audit: entry}))

	// then every counter they added to is back to zero
	var followers, kudos, bookmarks, comments, chapterComments int
	require.NoError(t, w.repos.DB().QueryRowContext(ctx, `
		SELECT (SELECT follower_count FROM categories WHERE id = $1),
		       f.kudos_count, f.bookmark_count, f.comment_count,
		       (SELECT comment_count FROM fanfic_chapters WHERE id = $3)
		FROM fanfics f WHERE f.id = $2`, w.category, story, chapter).Scan(&followers, &kudos, &bookmarks, &comments, &chapterComments))
	assert.Zero(t, followers)
	assert.Zero(t, kudos)
	assert.Zero(t, bookmarks)
	assert.Zero(t, comments)
	assert.Zero(t, chapterComments)
	w.totalsAgreeWithARecount(t)
	w.tagCountsAgreeWithARecount(t)
}

func TestCategoryTotals_GivingAStoryAFandomMovesItOutOfNoFandom(t *testing.T) {
	// given a story with no fandom
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Poems", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = nil })

	// when
	w.exec(t, `INSERT INTO fanfic_categories (fanfic_id, category_id, position) VALUES ($1, $2, 0)`, story, w.category)

	// then
	noFandom, err := w.repos.Category.CountWithoutFandom(ctx, spec.CatalogueCounts{Reader: aMember})
	require.NoError(t, err)
	member, _ := w.animeTotals(t)
	assert.Zero(t, noFandom.StoryCount)
	assert.Equal(t, 1, member.StoryCount)
	w.totalsAgreeWithARecount(t)
}

func TestCategoryTotals_DeletingAUniverseTakesItOffOriginalUniversesAndRestoringItPutsItBack(t *testing.T) {
	// given a universe with one story in it
	w := newStoryWorld(t)
	ctx := context.Background()
	var universe, home uuid.UUID
	require.NoError(t, w.repos.DB().QueryRowContext(ctx, `INSERT INTO universes (owner_id, overview) VALUES ($1, '') RETURNING id`, w.author).Scan(&universe))
	require.NoError(t, w.repos.DB().QueryRowContext(ctx, `INSERT INTO categories (kind, universe_id, name, status, created_by) VALUES ('universe', $1, 'Station Nine', 'reviewed', $2) RETURNING id`, universe, w.author).Scan(&home))
	w.story(t, "Signals", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{home} })
	before, err := w.repos.Category.CountUniverses(ctx, spec.CatalogueCounts{Reader: aMember})
	require.NoError(t, err)

	// when
	w.exec(t, `UPDATE universes SET deleted_at = NOW() WHERE id = $1`, universe)
	deleted, deletedErr := w.repos.Category.CountUniverses(ctx, spec.CatalogueCounts{Reader: aMember})
	w.totalsAgreeWithARecount(t)
	w.exec(t, `UPDATE universes SET deleted_at = NULL WHERE id = $1`, universe)
	restored, restoredErr := w.repos.Category.CountUniverses(ctx, spec.CatalogueCounts{Reader: aMember})

	// then
	require.NoError(t, deletedErr)
	require.NoError(t, restoredErr)
	assert.Equal(t, 1, before.CategoryCount)
	assert.Equal(t, 1, before.StoryCount)
	assert.Zero(t, deleted.CategoryCount)
	assert.Zero(t, deleted.StoryCount)
	assert.Equal(t, before, restored)
	w.totalsAgreeWithARecount(t)
}

func TestCategoryTotals_ACrossoverInsideOneMediaTypeCountsOnce(t *testing.T) {
	// given one story filed in two anime fandoms
	w := newStoryWorld(t)
	other := daotest.CreateCategory(t, w.repos, w.author, "Spice and Wolf")
	w.story(t, "Crossover", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{w.category, other} })

	// when
	member, visitor := w.animeTotals(t)

	// then each fandom has it, and the media type counts the story once
	assert.Equal(t, storyCounts{1, 1}, w.counts(t, w.category))
	assert.Equal(t, storyCounts{1, 1}, w.counts(t, other))
	assert.Equal(t, 1, member.StoryCount)
	assert.Equal(t, 1, visitor.StoryCount)
}

func TestCategoryTotals_ACrossoverBetweenMediaTypesCountsInEach(t *testing.T) {
	// given one story filed in an anime fandom and a book fandom
	w := newStoryWorld(t)
	book, err := w.repos.Category.CreateMedia(context.Background(), spec.NewMediaCategory{MediaType: "books", Name: "Earthsea", CreatedBy: w.author})
	require.NoError(t, err)
	w.story(t, "Crossover", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{w.category, book} })

	// when
	anime, _ := w.animeTotals(t)
	books, err := w.repos.Category.GetMediaTypeTotals(context.Background(), spec.MediaTypeTotalsLookup{Slug: "books", Reader: aMember})

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, anime.StoryCount)
	assert.Equal(t, 1, books.StoryCount)
}

func TestCategoryCounts_FilingOrderKeepsTheFandomPositions(t *testing.T) {
	// given two fandoms, the one with the larger id listed first
	w := newStoryWorld(t)
	other := daotest.CreateCategory(t, w.repos, w.author, "Spice and Wolf")
	first, second := w.category, other
	if bytes.Compare(first[:], second[:]) < 0 {
		first, second = second, first
	}

	// when
	story := w.story(t, "Crossover", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{first, second} })

	// then the fandom listed first keeps the first position
	var position int
	err := w.repos.DB().QueryRowContext(context.Background(), `SELECT position FROM fanfic_categories WHERE fanfic_id = $1 AND category_id = $2`, story, first).Scan(&position)
	require.NoError(t, err)
	assert.Equal(t, 0, position)
}

func TestCategoryCounts_DeletingTheWriterStopsCountingTheirStories(t *testing.T) {
	// given a story by a writer who is about to delete their account
	w := newStoryWorld(t)
	writer := daotest.CreateUser(t, w.repos)
	w.story(t, "The Grey Wolf", func(s *spec.NewFanfic) { s.UserID = writer.ID })

	// when
	w.exec(t, `DELETE FROM users WHERE id = $1`, writer.ID)

	// then
	assert.Equal(t, storyCounts{}, w.counts(t, w.category))
	w.totalsAgreeWithARecount(t)
}

func TestCategoryCounts_MergingAFandomMovesItsStoriesAndDropsItFromTheTotal(t *testing.T) {
	// given two fandoms, one story in each and one crossover in both
	w := newStoryWorld(t)
	source := daotest.CreateCategory(t, w.repos, w.author, "Gosick (Anime)")
	w.story(t, "Kept", nil)
	w.story(t, "Moved", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{source} })
	w.story(t, "Crossover", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{w.category, source} })

	// when
	require.NoError(t, w.repos.Wrangling.MergeCategory(context.Background(), spec.CategoryMerge{SourceID: source, TargetID: w.category}))

	// then the crossover is not counted twice and the merged fandom is gone from the totals
	assert.Equal(t, storyCounts{3, 3}, w.counts(t, w.category))
	assert.Equal(t, storyCounts{}, w.counts(t, source))

	member, _ := w.animeTotals(t)
	assert.Equal(t, 3, member.StoryCount)
	assert.Equal(t, 1, member.CategoryCount)
	w.totalsAgreeWithARecount(t)
}

func TestCategoryCounts_ChangingAFandomsMediaTypeMovesItsTotals(t *testing.T) {
	// given a fandom with a story
	w := newStoryWorld(t)
	w.story(t, "The Grey Wolf", nil)

	// when
	w.exec(t, `UPDATE categories SET media_type = 'books' WHERE id = $1`, w.category)

	// then
	anime, _ := w.animeTotals(t)
	assert.Equal(t, 0, anime.StoryCount)
	assert.Equal(t, 0, anime.CategoryCount)

	books, err := w.repos.Category.GetMediaTypeTotals(context.Background(), spec.MediaTypeTotalsLookup{Slug: "books", Reader: aMember})
	require.NoError(t, err)
	assert.Equal(t, 1, books.StoryCount)
	assert.Equal(t, 1, books.CategoryCount)
	w.totalsAgreeWithARecount(t)
}

func TestCategoryTotals_OtherCountsItsFandomsAndNoFandomCountsTheRest(t *testing.T) {
	// given a story in a fandom filed under Other, a General story with no fandom, and a Mature one with no fandom
	w := newStoryWorld(t)
	ctx := context.Background()
	podcast, err := w.repos.Category.CreateMedia(ctx, spec.NewMediaCategory{MediaType: "other", Name: "The Magnus Archives", CreatedBy: w.author})
	require.NoError(t, err)
	w.story(t, "Statement", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{podcast} })
	w.story(t, "Poems", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = nil })
	w.story(t, "Grown-up poems", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = nil
		s.Rating = "mature"
	})

	// when
	other, err := w.repos.Category.GetMediaTypeTotals(ctx, spec.MediaTypeTotalsLookup{Slug: "other", Reader: aMember})
	require.NoError(t, err)
	noFandom, err := w.repos.Category.CountWithoutFandom(ctx, spec.CatalogueCounts{Reader: aMember})
	require.NoError(t, err)
	hidingMature, err := w.repos.Category.CountWithoutFandom(ctx, spec.CatalogueCounts{Reader: spec.Reader{ID: aMember.ID, HidesMature: true}})

	// then Other holds only its fandom's story, and No fandom both, with the Mature one hidden from a reader who hides Mature
	require.NoError(t, err)
	assert.Equal(t, 1, other.CategoryCount)
	assert.Equal(t, 1, other.StoryCount)
	assert.Equal(t, 2, noFandom.StoryCount)
	assert.Equal(t, 1, hidingMature.StoryCount)
	assert.Equal(t, 1, hidingMature.HiddenCount)
}

func TestCatalogueCounts_LeaveOutBannedAndBlockedAuthorsAndSplitByLanguage(t *testing.T) {
	// given an English and a Spanish story in the fandom, and another writer's story
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Lamps", nil)
	w.story(t, "Faroles", func(s *spec.NewFanfic) { s.Language = "es" })
	other := daotest.CreateUser(t, w.repos).ID
	w.story(t, "Elsewhere", func(s *spec.NewFanfic) {
		s.UserID = other
		s.Relations.Tags = []string{"Lamps"}
	})
	englishOnly := spec.Reader{ID: aMember.ID, Languages: []string{"en"}}

	// when
	everything, everythingErr := w.repos.Category.GetMediaTypeTotals(ctx, spec.MediaTypeTotalsLookup{Slug: "anime", Reader: aMember})
	english, englishErr := w.repos.Category.GetMediaTypeTotals(ctx, spec.MediaTypeTotalsLookup{Slug: "anime", Reader: englishOnly})
	blocked, blockedErr := w.repos.Category.GetMediaTypeTotals(ctx, spec.MediaTypeTotalsLookup{Slug: "anime", Reader: aMember, ExcludeUserIDs: []uuid.UUID{other}})
	w.exec(t, `UPDATE users SET banned_at = NOW() WHERE id = $1`, other)
	banned, bannedErr := w.repos.Category.GetMediaTypeTotals(ctx, spec.MediaTypeTotalsLookup{Slug: "anime", Reader: aMember})

	// then
	require.NoError(t, everythingErr)
	require.NoError(t, englishErr)
	require.NoError(t, blockedErr)
	require.NoError(t, bannedErr)
	assert.Equal(t, 3, everything.StoryCount)
	assert.Equal(t, 2, english.StoryCount)
	assert.Equal(t, 1, english.HiddenCount)
	assert.Equal(t, 2, blocked.StoryCount)
	assert.Zero(t, blocked.HiddenCount)
	assert.Equal(t, 2, banned.StoryCount)
	assert.Zero(t, banned.HiddenCount)
	w.totalsAgreeWithARecount(t)
	w.tagCountsAgreeWithARecount(t)
	w.pairingCountsAgreeWithARecount(t)
}

func (w storyWorld) readerHidingMature(t *testing.T) uuid.UUID {
	t.Helper()

	reader := daotest.CreateUser(t, w.repos).ID
	w.exec(t, `UPDATE users SET hide_mature = TRUE WHERE id = $1`, reader)

	return reader
}

func TestStoryList_HidesMatureStoriesFromAReaderWhoAskedExceptTheirOwn(t *testing.T) {
	// given mature, explicit and teen stories by someone else, and a mature story by the reader
	w := newStoryWorld(t)
	reader := w.readerHidingMature(t)
	w.story(t, "Teen", func(s *spec.NewFanfic) { s.Rating = "teen" })
	w.story(t, "Mature", func(s *spec.NewFanfic) { s.Rating = "mature" })
	w.story(t, "Explicit", func(s *spec.NewFanfic) { s.Rating = "explicit" })
	w.story(t, "Mine", func(s *spec.NewFanfic) {
		s.Rating = "mature"
		s.UserID = reader
	})
	other := daotest.CreateUser(t, w.repos).ID

	tests := []struct {
		name   string
		viewer spec.Reader
		want   []string
	}{
		{name: "a reader who hides them keeps only their own", viewer: spec.Reader{ID: reader, HidesMature: true}, want: []string{"Teen", "Mine"}},
		{name: "a reader who has not asked sees them all", viewer: spec.Reader{ID: other}, want: []string{"Teen", "Mature", "Explicit", "Mine"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			filter := w.filter()
			filter.Reader = tc.viewer

			// when
			got, total, _, err := w.repos.Fanfic.List(context.Background(), filter)

			// then
			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, titles(got))
			assert.Equal(t, len(tc.want), total)
		})
	}
}

func TestSearch_HidesMatureStoriesFromAReaderWhoAskedExceptTheirOwn(t *testing.T) {
	// given
	w := newStoryWorld(t)
	reader := w.readerHidingMature(t)
	w.story(t, "Lantern teen", func(s *spec.NewFanfic) { s.Rating = "teen" })
	w.story(t, "Lantern mature", func(s *spec.NewFanfic) { s.Rating = "mature" })
	w.story(t, "Lantern mine", func(s *spec.NewFanfic) {
		s.Rating = "explicit"
		s.UserID = reader
	})

	// when
	got := searchFor(t, w, "lantern", spec.SearchScope{ViewerID: reader, SignedIn: true, Adult: true}, model.SearchEntityFanfic)

	// then
	assert.ElementsMatch(t, []string{"Lantern teen", "Lantern mine"}, got)
}

func TestBookmarks_HideMatureStoriesFromAReaderWhoAsked(t *testing.T) {
	// given a writer's public bookmarks on one teen and one mature story
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := w.readerHidingMature(t)
	teen := w.story(t, "Teen", func(s *spec.NewFanfic) { s.Rating = "teen" })
	mature := w.story(t, "Mature", func(s *spec.NewFanfic) { s.Rating = "mature" })
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: w.author, FanficID: teen}))
	require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: w.author, FanficID: mature}))

	// when
	got, total, hidden, err := w.repos.Bookmark.ListByUser(ctx, spec.BookmarkPage{UserID: w.author, Reader: spec.Reader{ID: reader, HidesMature: true}, Limit: 10})

	// then
	require.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, 1, total)
	assert.Equal(t, 1, hidden)
	assert.Equal(t, teen, got[0].FanficID)
}

func TestStoryList_FandomSortKeysFollowTheStory(t *testing.T) {
	// given a story filed in a fandom
	w := newStoryWorld(t)
	story := w.story(t, "The Grey Wolf", nil)

	// when the story's sort values change
	w.exec(t, `UPDATE fanfics SET view_count = 7, word_count = 900, updated_at = '2020-01-02Z', published_at = '2020-01-01Z' WHERE id = $1`, story)

	// then the fandom's copy matches
	var views, words int
	var same bool
	err := w.repos.DB().QueryRowContext(context.Background(), `
		SELECT fc.view_count, fc.word_count, fc.updated_at = f.updated_at AND fc.published_at = f.published_at
		FROM fanfic_categories fc JOIN fanfics f ON f.id = fc.fanfic_id WHERE fc.fanfic_id = $1`, story).Scan(&views, &words, &same)
	require.NoError(t, err)
	assert.Equal(t, 7, views)
	assert.Equal(t, 900, words)
	assert.True(t, same)
}

func TestStoryList_NewFilingsCopyTheStorysSortKeys(t *testing.T) {
	// given a story with views, and another fandom
	w := newStoryWorld(t)
	other := daotest.CreateCategory(t, w.repos, w.author, "Spice and Wolf")
	story := w.story(t, "The Grey Wolf", nil)
	w.exec(t, `UPDATE fanfics SET view_count = 7 WHERE id = $1`, story)

	// when it is also filed in the other fandom
	w.exec(t, `INSERT INTO fanfic_categories (fanfic_id, category_id, position) VALUES ($1, $2, 1)`, story, other)

	// then
	var views int
	err := w.repos.DB().QueryRowContext(context.Background(), `SELECT view_count FROM fanfic_categories WHERE fanfic_id = $1 AND category_id = $2`, story, other).Scan(&views)
	require.NoError(t, err)
	assert.Equal(t, 7, views)
}

func TestStoryList_SearchesInsideAFandom(t *testing.T) {
	// given a match in the fandom, a story that does not match, and a match in another fandom
	w := newStoryWorld(t)
	other := daotest.CreateCategory(t, w.repos, w.author, "Spice and Wolf")
	w.story(t, "The Lantern Keeper", nil)
	w.story(t, "The Grey Wolf", nil)
	w.story(t, "Lantern Elsewhere", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{other} })
	filter := w.filter()
	filter.Search = "lantern"

	// when
	got, total, _, err := w.repos.Fanfic.List(context.Background(), filter)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "The Lantern Keeper", got[0].Title)
	assert.Equal(t, 1, total)
}

func TestStoryList_SortsInsideAFandom(t *testing.T) {
	// given stories that each lead on a different sort, and one in another fandom
	w := newStoryWorld(t)
	other := daotest.CreateCategory(t, w.repos, w.author, "Spice and Wolf")
	viewed := w.story(t, "Viewed", nil)
	long := w.story(t, "Long", nil)
	recent := w.story(t, "Recent", nil)
	w.story(t, "Elsewhere", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{other} })
	w.exec(t, `UPDATE fanfics SET updated_at = '2020-01-01Z', view_count = 50, published_at = '2021-01-01Z' WHERE id = $1`, viewed)
	w.exec(t, `UPDATE fanfics SET updated_at = '2020-01-02Z', word_count = 5000, published_at = '2022-01-01Z' WHERE id = $1`, long)
	w.exec(t, `UPDATE fanfics SET updated_at = '2020-01-03Z', published_at = '2020-06-01Z' WHERE id = $1`, recent)

	tests := []struct {
		name      string
		sort      string
		ascending bool
		want      []string
	}{
		{name: "updated", sort: "updated", want: []string{"Recent", "Long", "Viewed"}},
		{name: "published", sort: "published", want: []string{"Long", "Viewed", "Recent"}},
		{name: "hits", sort: "hits", want: []string{"Viewed", "Recent", "Long"}},
		{name: "words", sort: "words", want: []string{"Long", "Recent", "Viewed"}},
		{name: "updated ascending", sort: "updated", ascending: true, want: []string{"Viewed", "Long", "Recent"}},
		{name: "published ascending", sort: "published", ascending: true, want: []string{"Recent", "Viewed", "Long"}},
		{name: "hits ascending", sort: "hits", ascending: true, want: []string{"Long", "Recent", "Viewed"}},
		{name: "words ascending", sort: "words", ascending: true, want: []string{"Viewed", "Recent", "Long"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			filter := w.filter()
			filter.Sort = tc.sort
			filter.Ascending = tc.ascending

			// when
			got, total, _, err := w.repos.Fanfic.List(context.Background(), filter)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, titles(got))
			assert.Equal(t, 3, total)
		})
	}
}

func TestStoryList_ACappedCountStopsJustPastTheCap(t *testing.T) {
	// given more stories than the cap
	w := newStoryWorld(t)
	for _, title := range []string{"One", "Two", "Three", "Four"} {
		w.story(t, title, nil)
	}
	filter := w.filter()
	filter.CountCap = 2
	filter.Limit = 1

	// when
	got, total, _, err := w.repos.Fanfic.List(context.Background(), filter)

	// then one past the cap is enough to say there are more
	require.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, 3, total)
}

func TestStoryList_AMergedFandomStillListsItsStories(t *testing.T) {
	// given a fandom merged into another, keeping the old address
	w := newStoryWorld(t)
	source := daotest.CreateCategory(t, w.repos, w.author, "Gosick (Anime)")
	w.story(t, "Moved", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{source} })
	require.NoError(t, w.repos.Wrangling.MergeCategory(context.Background(), spec.CategoryMerge{SourceID: source, TargetID: w.category}))
	filter := w.filter()
	filter.CategoryID = &source

	// when
	got, total, _, err := w.repos.Fanfic.List(context.Background(), filter)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"Moved"}, titles(got))
	assert.Equal(t, 1, total)
}

func TestStoryList_AnUnknownFandomListsNothing(t *testing.T) {
	// given
	w := newStoryWorld(t)
	w.story(t, "The Grey Wolf", nil)
	unknown := uuid.New()
	filter := w.filter()
	filter.CategoryID = &unknown

	// when
	got, total, _, err := w.repos.Fanfic.List(context.Background(), filter)

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Zero(t, total)
}

func TestStoryList_FacetsStopAtTheCap(t *testing.T) {
	// given three stories in English and a cap of two
	w := newStoryWorld(t)
	for _, title := range []string{"One", "Two", "Three"} {
		w.story(t, title, nil)
	}
	filter := w.filter()
	filter.CountCap = 2
	filter.WithFacets = true

	// when
	_, _, facets, err := w.repos.Fanfic.List(context.Background(), filter)

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, facets.Language["en"])
}

func TestCategoryDAO_ListByMediaTypeFilesEachNameUnderItsFirstLetter(t *testing.T) {
	tests := []struct {
		name   string
		letter string
	}{
		{name: "Émile", letter: "E"},
		{name: "mushishi", letter: "M"},
		{name: "ゴシック", letter: "#"},
		{name: "07-Ghost", letter: "#"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			w := newStoryWorld(t)
			fandom := daotest.CreateCategory(t, w.repos, w.author, tc.name)
			w.story(t, "The Grey Wolf", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{fandom} })

			// when
			got, total, err := w.repos.Category.ListByMediaType(context.Background(), spec.MediaCategoryListing{MediaType: "anime", Reader: spec.Reader{ID: uuid.New()}, Letter: tc.letter, Limit: 20})

			// then
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tc.name, got[0].Name)
			assert.Equal(t, 1, total)
		})
	}
}

func TestCategoryDAO_ListByMediaTypeSortsAndPagesOnTheStoredCounts(t *testing.T) {
	// given a fandom with more stories, one of them hidden from visitors
	w := newStoryWorld(t)
	busy := daotest.CreateCategory(t, w.repos, w.author, "Zebra")
	w.story(t, "One", nil)
	inBusy := func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{busy} }
	w.story(t, "Two", inBusy)
	w.story(t, "Three", func(s *spec.NewFanfic) {
		inBusy(s)
		s.Visibility = "registered"
	})
	names := func(rows []model.CategorySummary) []string {
		out := make([]string, 0, len(rows))
		for _, row := range rows {
			out = append(out, row.Name)
		}

		return out
	}

	tests := []struct {
		name    string
		listing spec.MediaCategoryListing
		want    []string
		count   int
	}{
		{name: "most stories first for a member", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}, Limit: 20}, want: []string{"Zebra", "GOSICK"}, count: 2},
		{name: "ties fall back to the name for a visitor", listing: spec.MediaCategoryListing{Limit: 20}, want: []string{"GOSICK", "Zebra"}, count: 1},
		{name: "fewest stories first turns the list round", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}, Ascending: true, Limit: 20}, want: []string{"GOSICK", "Zebra"}, count: 1},
		{name: "A to Z ignores the counts", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}, Sort: spec.CategorySortName, Ascending: true, Limit: 20}, want: []string{"GOSICK", "Zebra"}, count: 1},
		{name: "Z to A", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}, Sort: spec.CategorySortName, Limit: 20}, want: []string{"Zebra", "GOSICK"}, count: 2},
		{name: "newest fandom first", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}, Sort: spec.CategorySortCreated, Limit: 20}, want: []string{"Zebra", "GOSICK"}, count: 2},
		{name: "oldest fandom first", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}, Sort: spec.CategorySortCreated, Ascending: true, Limit: 20}, want: []string{"GOSICK", "Zebra"}, count: 1},
		{name: "a page holds only its share", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}, Limit: 1, Offset: 1}, want: []string{"GOSICK"}, count: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			tc.listing.MediaType = "anime"

			// when
			got, total, err := w.repos.Category.ListByMediaType(context.Background(), tc.listing)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, names(got))
			assert.Equal(t, 2, total)
			assert.Equal(t, tc.count, got[0].StoryCount)
		})
	}
}

func TestCategoryDAO_ListByMediaTypeSortsByFollowers(t *testing.T) {
	// given a fandom with a follower and one without
	w := newStoryWorld(t)
	ctx := context.Background()
	zebra := daotest.CreateCategory(t, w.repos, w.author, "Zebra")
	w.story(t, "One", nil)
	w.story(t, "Two", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{zebra} })
	reader := daotest.CreateUser(t, w.repos).ID
	require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader, TargetKind: spec.SubscriptionFandom, TargetID: w.category}))

	tests := []struct {
		name      string
		ascending bool
		want      []string
		count     int
	}{
		{name: "most followed first", want: []string{"GOSICK", "Zebra"}, count: 1},
		{name: "least followed first", ascending: true, want: []string{"Zebra", "GOSICK"}, count: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, _, err := w.repos.Category.ListByMediaType(ctx, spec.MediaCategoryListing{MediaType: "anime", Reader: spec.Reader{ID: uuid.New()}, Sort: spec.CategorySortFollowers, Ascending: tc.ascending, Limit: 20})

			// then
			require.NoError(t, err)
			require.Len(t, got, 2)
			assert.Equal(t, tc.want, []string{got[0].Name, got[1].Name})
			assert.Equal(t, tc.count, got[0].FollowerCount)
		})
	}
}

func TestCategoryDAO_ListByMediaTypeSearchFindsAFandomByAnyOfItsNames(t *testing.T) {
	// given a fandom with another name, and another fandom that matches neither search
	w := newStoryWorld(t)
	require.NoError(t, w.repos.Category.AddAlias(context.Background(), w.category, "ゴシック"))
	spice := daotest.CreateCategory(t, w.repos, w.author, "Spice and Wolf")
	w.story(t, "One", nil)
	w.story(t, "Two", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{spice} })

	tests := []struct {
		name   string
		search string
		letter string
		want   int
	}{
		{name: "by its name", search: "gosick", want: 1},
		{name: "by the start of its name", search: "gos", want: 1},
		{name: "by another name", search: "ゴシック", want: 1},
		{name: "by a typo", search: "gosik", want: 1},
		{name: "inside the letter it is filed under", search: "gosick", letter: "G", want: 1},
		{name: "not under another letter", search: "gosick", letter: "S", want: 0},
		{name: "nothing else matches", search: "umineko", want: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, total, err := w.repos.Category.ListByMediaType(context.Background(), spec.MediaCategoryListing{MediaType: "anime", Reader: spec.Reader{ID: uuid.New()}, Search: tc.search, Letter: tc.letter, Limit: 20})

			// then
			require.NoError(t, err)
			assert.Len(t, got, tc.want)
			assert.Equal(t, tc.want, total)
		})
	}
}

func TestCategoryDAO_ListByMediaTypeCountsMatureStoriesOnlyForReadersWhoSeeThem(t *testing.T) {
	// given a fandom whose only story is Mature
	w := newStoryWorld(t)
	fandom := daotest.CreateCategory(t, w.repos, w.author, "Mature Only")
	w.story(t, "Grown-up", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{fandom}
		s.Rating = "mature"
	})

	tests := []struct {
		name    string
		listing spec.MediaCategoryListing
		stories int
		hidden  int
	}{
		{name: "a visitor sees it as hidden", listing: spec.MediaCategoryListing{}, hidden: 1},
		{name: "a member who shows Mature stories counts it", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}}, stories: 1},
		{name: "a member who hides Mature stories sees it as hidden", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New(), HidesMature: true}}, hidden: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			tc.listing.MediaType = "anime"
			tc.listing.Search = "mature"
			tc.listing.Limit = 20

			// when
			got, total, err := w.repos.Category.ListByMediaType(context.Background(), tc.listing)

			// then
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, 1, total)
			assert.Equal(t, tc.stories, got[0].StoryCount)
			assert.Equal(t, tc.hidden, got[0].HiddenCount)
		})
	}
}

func TestCategoryDAO_ListByMediaTypeCountsNotRatedStoriesForEveryoneSignedIn(t *testing.T) {
	// given a fandom with one Teen story and one Not rated story
	w := newStoryWorld(t)
	fandom := daotest.CreateCategory(t, w.repos, w.author, "Unrated Lamps")
	w.story(t, "Rated", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{fandom}
		s.Rating = "teen"
	})
	w.story(t, "Unrated", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{fandom}
		s.Rating = "not_rated"
	})

	tests := []struct {
		name    string
		listing spec.MediaCategoryListing
		stories int
		hidden  int
	}{
		{name: "a visitor sees it as hidden", listing: spec.MediaCategoryListing{}, stories: 1, hidden: 1},
		{name: "a member who shows Mature stories counts it", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New()}}, stories: 2},
		{name: "a member who hides Mature stories still counts it", listing: spec.MediaCategoryListing{Reader: spec.Reader{ID: uuid.New(), HidesMature: true}}, stories: 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			tc.listing.MediaType = "anime"
			tc.listing.Search = "unrated"
			tc.listing.Limit = 20

			// when
			got, total, err := w.repos.Category.ListByMediaType(context.Background(), tc.listing)

			// then
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, 1, total)
			assert.Equal(t, tc.stories, got[0].StoryCount)
			assert.Equal(t, tc.hidden, got[0].HiddenCount)
		})
	}
}

func TestCategoryDAO_ListByMediaTypeCountsOnlyTheReadersLanguagesAndTheRestAsHidden(t *testing.T) {
	// given a fandom with an English, a German and a Japanese story
	w := newStoryWorld(t)
	fandom := daotest.CreateCategory(t, w.repos, w.author, "Lantern Tongues")
	for title, language := range map[string]string{"English": "en", "German": "de", "Japanese": "ja"} {
		w.story(t, title, func(s *spec.NewFanfic) {
			s.Relations.CategoryIDs = []uuid.UUID{fandom}
			s.Language = language
		})
	}

	tests := []struct {
		name    string
		reader  spec.Reader
		stories int
		hidden  int
	}{
		{name: "a member reading every language counts them all", reader: spec.Reader{ID: uuid.New()}, stories: 3},
		{name: "a member reading English and German", reader: spec.Reader{ID: uuid.New(), Languages: []string{"en", "de"}}, stories: 2, hidden: 1},
		{name: "a visitor reading English", reader: spec.Reader{Languages: []string{"en"}}, stories: 1, hidden: 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, total, err := w.repos.Category.ListByMediaType(context.Background(), spec.MediaCategoryListing{MediaType: "anime", Reader: tc.reader, Search: "tongues", Limit: 20})

			// then
			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, 1, total)
			assert.Equal(t, tc.stories, got[0].StoryCount)
			assert.Equal(t, tc.hidden, got[0].HiddenCount)
		})
	}
}

func TestCategoryDAO_LanguageCountsFollowAStoryThatChangesLanguageRatingOrFandom(t *testing.T) {
	// given an English Teen story
	w := newStoryWorld(t)
	ctx := context.Background()
	fandom := daotest.CreateCategory(t, w.repos, w.author, "Lantern Moves")
	story := w.story(t, "Moving", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{fandom}
		s.Language = "en"
	})
	listing := func(language string) spec.MediaCategoryListing {
		return spec.MediaCategoryListing{MediaType: "anime", Reader: spec.Reader{ID: uuid.New(), Languages: []string{language}}, Search: "moves", Limit: 20}
	}

	// when it turns German and Mature in one change
	w.exec(t, `UPDATE fanfics SET language = 'de', rating = 'mature' WHERE id = $1`, story)
	english, _, englishErr := w.repos.Category.ListByMediaType(ctx, listing("en"))
	german, _, germanErr := w.repos.Category.ListByMediaType(ctx, listing("de"))

	// then
	require.NoError(t, englishErr)
	require.NoError(t, germanErr)
	require.Len(t, english, 1)
	require.Len(t, german, 1)
	assert.Equal(t, 0, english[0].StoryCount)
	assert.Equal(t, 1, english[0].HiddenCount)
	assert.Equal(t, 1, german[0].StoryCount)
	assert.Equal(t, 0, german[0].HiddenCount)

	// when it leaves the fandom
	w.exec(t, `DELETE FROM fanfic_categories WHERE fanfic_id = $1`, story)
	gone, _, goneErr := w.repos.Category.ListByMediaType(ctx, listing("de"))

	// then
	require.NoError(t, goneErr)
	assert.Empty(t, gone)
}

func TestCategoryDAO_ListByMediaTypeLeavesOutFandomsShowingNoStories(t *testing.T) {
	// given a fandom with a public story, one with only a members-only story, one with only a Mature story, and one picked but never posted in
	w := newStoryWorld(t)
	membersOnly := daotest.CreateCategory(t, w.repos, w.author, "Members Only")
	mature := daotest.CreateCategory(t, w.repos, w.author, "Mature Only")
	daotest.CreateCategory(t, w.repos, w.author, "Never Posted In")
	w.story(t, "Public", nil)
	w.story(t, "Hidden", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{membersOnly}
		s.Visibility = "registered"
	})
	w.story(t, "Grown-up", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{mature}
		s.Rating = "mature"
	})
	member, visitor := w.animeTotals(t)
	catalogued := map[bool]int{true: member.CategoryCount, false: visitor.CategoryCount}

	tests := []struct {
		name     string
		signedIn bool
		search   string
		want     []string
	}{
		{name: "a member sees every fandom with stories", signedIn: true, want: []string{"GOSICK", "Mature Only", "Members Only"}},
		{name: "a visitor sees the fandoms with public stories, Mature ones included", want: []string{"GOSICK", "Mature Only"}},
		{name: "a search leaves out the empty one too", signedIn: true, search: "only", want: []string{"Mature Only", "Members Only"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			reader := spec.Reader{}
			if tc.signedIn {
				reader.ID = uuid.New()
			}

			// when
			got, total, err := w.repos.Category.ListByMediaType(context.Background(), spec.MediaCategoryListing{MediaType: "anime", Reader: reader, Search: tc.search, Sort: spec.CategorySortName, Ascending: true, Limit: 20})

			// then the list and its count agree
			require.NoError(t, err)
			listed := make([]string, 0, len(got))
			for _, row := range got {
				listed = append(listed, row.Name)
			}
			assert.Equal(t, tc.want, listed)
			assert.Equal(t, len(tc.want), total)

			if tc.search == "" {
				assert.Equal(t, len(tc.want), catalogued[tc.signedIn])
			}
		})
	}
}
