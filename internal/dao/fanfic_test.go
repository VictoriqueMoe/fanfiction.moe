package dao_test

import (
	"context"
	"testing"
	"time"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var allRatings = []string{"general", "teen", "mature", "explicit", "not_rated"}

type (
	storyWorld struct {
		repos      *repository.Repositories
		author     uuid.UUID
		category   uuid.UUID
		victorique uuid.UUID
		kazuya     uuid.UUID
		avril      uuid.UUID
		grevil     uuid.UUID
	}
)

func newStoryWorld(t *testing.T) storyWorld {
	t.Helper()

	repos := daotest.NewRepos(t)
	author := daotest.CreateUser(t, repos)
	category := daotest.CreateCategory(t, repos, author.ID, "GOSICK")

	return storyWorld{
		repos:      repos,
		author:     author.ID,
		category:   category,
		victorique: daotest.CreateCharacter(t, repos, category, author.ID, "Victorique de Blois"),
		kazuya:     daotest.CreateCharacter(t, repos, category, author.ID, "Kazuya Kujou"),
		avril:      daotest.CreateCharacter(t, repos, category, author.ID, "Avril Bradley"),
		grevil:     daotest.CreateCharacter(t, repos, category, author.ID, "Grevil de Blois"),
	}
}

func (w storyWorld) story(t *testing.T, title string, edit func(*spec.NewFanfic)) uuid.UUID {
	t.Helper()

	s := daotest.PublishedFanfic(w.author, title, spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}})
	if edit != nil {
		edit(&s)
	}

	return daotest.CreateFanfic(t, w.repos, s)
}

func (w storyWorld) filter() spec.FanficListFilter {
	return spec.FanficListFilter{
		SignedIn:   true,
		CategoryID: &w.category,
		Ratings:    allRatings,
		Sort:       "updated",
		Limit:      20,
	}
}

func titles(rows []model.FanficRow) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Title)
	}

	return out
}

func paired(group int, ids ...uuid.UUID) []spec.FanficCharacterChoice {
	out := make([]spec.FanficCharacterChoice, 0, len(ids))
	for _, id := range ids {
		out = append(out, spec.FanficCharacterChoice{CharacterID: id, PairingGroup: new(group)})
	}

	return out
}

func single(ids ...uuid.UUID) []spec.FanficCharacterChoice {
	out := make([]spec.FanficCharacterChoice, 0, len(ids))
	for _, id := range ids {
		out = append(out, spec.FanficCharacterChoice{CharacterID: id})
	}

	return out
}

func TestFanficDAO_ListHidesDraftsAndRegisteredOnlyStoriesFromTheWrongReaders(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Public", nil)
	w.story(t, "Members only", func(s *spec.NewFanfic) { s.Visibility = "registered" })
	w.story(t, "Draft", func(s *spec.NewFanfic) { s.Status = "draft" })

	anonymous := w.filter()
	anonymous.SignedIn = false

	author := w.filter()
	author.ViewerID = w.author
	author.IncludeOwnDrafts = true

	// when
	anonymousRows, _, _, anonymousErr := w.repos.Fanfic.List(ctx, anonymous)
	memberRows, _, _, memberErr := w.repos.Fanfic.List(ctx, w.filter())
	authorRows, _, _, authorErr := w.repos.Fanfic.List(ctx, author)

	// then
	require.NoError(t, anonymousErr)
	require.NoError(t, memberErr)
	require.NoError(t, authorErr)
	assert.ElementsMatch(t, []string{"Public"}, titles(anonymousRows))
	assert.ElementsMatch(t, []string{"Public", "Members only"}, titles(memberRows))
	assert.ElementsMatch(t, []string{"Public", "Members only", "Draft"}, titles(authorRows))
}

func TestFanficDAO_ListPairingMeansTheChosenCharactersShareAPairingGroup(t *testing.T) {
	// given one story pairing Victorique with Kazuya and another that only has them both in it
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Together", func(s *spec.NewFanfic) { s.Relations.Characters = paired(0, w.victorique, w.kazuya) })
	w.story(t, "Side by side", func(s *spec.NewFanfic) {
		s.Relations.Characters = append(paired(0, w.victorique, w.avril), single(w.kazuya)...)
	})

	filter := w.filter()
	filter.Characters = [4]*uuid.UUID{&w.victorique, &w.kazuya}

	pairing := filter
	pairing.Pairing = true

	// when
	anyRows, _, _, anyErr := w.repos.Fanfic.List(ctx, filter)
	pairRows, _, _, pairErr := w.repos.Fanfic.List(ctx, pairing)

	// then
	require.NoError(t, anyErr)
	require.NoError(t, pairErr)
	assert.ElementsMatch(t, []string{"Together", "Side by side"}, titles(anyRows))
	assert.Equal(t, []string{"Together"}, titles(pairRows))
}

func TestFanficDAO_ListWithoutPairingLeavesOutOnlyThePairing(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Together", func(s *spec.NewFanfic) { s.Relations.Characters = paired(0, w.victorique, w.grevil) })
	w.story(t, "Apart", func(s *spec.NewFanfic) { s.Relations.Characters = single(w.victorique, w.grevil) })
	w.story(t, "Neither", nil)

	without := w.filter()
	without.WithoutChars = [2]*uuid.UUID{&w.victorique, &w.grevil}

	withoutPairing := without
	withoutPairing.WithoutPairing = true

	// when
	withoutRows, _, _, withoutErr := w.repos.Fanfic.List(ctx, without)
	pairingRows, _, _, pairingErr := w.repos.Fanfic.List(ctx, withoutPairing)

	// then
	require.NoError(t, withoutErr)
	require.NoError(t, pairingErr)
	assert.Equal(t, []string{"Neither"}, titles(withoutRows))
	assert.ElementsMatch(t, []string{"Apart", "Neither"}, titles(pairingRows))
}

func TestFanficDAO_ListFiltersByGenresRatingLengthAndLanguage(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Mystery romance", func(s *spec.NewFanfic) { s.Relations.Genres = []string{"Mystery", "Romance"} })
	w.story(t, "Mystery only", func(s *spec.NewFanfic) { s.Relations.Genres = []string{"Mystery"} })
	w.story(t, "Explicit", func(s *spec.NewFanfic) { s.Rating = "explicit" })
	w.story(t, "Spanish", func(s *spec.NewFanfic) { s.Language = "es" })
	w.story(t, "Long", func(s *spec.NewFanfic) {
		s.FirstChapter = &spec.NewChapter{Title: "One", Body: "<p>words</p>", WordCount: 12000}
	})

	tests := []struct {
		name  string
		edit  func(*spec.FanficListFilter)
		wants []string
	}{
		{name: "both genres must be present", edit: func(f *spec.FanficListFilter) { f.GenreA, f.GenreB = "Mystery", "Romance" }, wants: []string{"Mystery romance"}},
		{name: "a genre can be left out", edit: func(f *spec.FanficListFilter) { f.GenreA, f.WithoutGenre = "Mystery", "Romance" }, wants: []string{"Mystery only"}},
		{name: "a rating range", edit: func(f *spec.FanficListFilter) { f.Ratings = []string{"mature", "explicit"} }, wants: []string{"Explicit"}},
		{name: "a language", edit: func(f *spec.FanficListFilter) { f.Language = "es" }, wants: []string{"Spanish"}},
		{name: "a length bucket", edit: func(f *spec.FanficListFilter) { f.MinWords = 10001 }, wants: []string{"Long"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := w.filter()
			tt.edit(&filter)

			// when
			rows, total, _, err := w.repos.Fanfic.List(ctx, filter)

			// then
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.wants, titles(rows))
			assert.Equal(t, len(tt.wants), total)
		})
	}
}

func TestFanficDAO_ListSearchesInTheStorysLanguageAndFallsBackToSimple(t *testing.T) {
	// given a Spanish summary the Spanish stemmer understands, and a Japanese title no stemmer splits
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Las bibliotecas", func(s *spec.NewFanfic) {
		s.Language = "es"
		s.Summary = "Ella vive entre bibliotecas antiguas."
	})
	w.story(t, "図書館の少女", func(s *spec.NewFanfic) { s.Language = "ja" })
	w.story(t, "Unrelated", nil)

	spanish := w.filter()
	spanish.Language = "es"
	spanish.Query = "biblioteca"

	japanese := w.filter()
	japanese.Query = "図書館"

	// when
	spanishRows, _, _, spanishErr := w.repos.Fanfic.List(ctx, spanish)
	japaneseRows, _, _, japaneseErr := w.repos.Fanfic.List(ctx, japanese)

	// then
	require.NoError(t, spanishErr)
	require.NoError(t, japaneseErr)
	assert.Equal(t, []string{"Las bibliotecas"}, titles(spanishRows))
	assert.Equal(t, []string{"図書館の少女"}, titles(japaneseRows))
}

func TestFanficDAO_ListCountsFacetsOverEveryMatchNotJustThePage(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "One", func(s *spec.NewFanfic) { s.Relations.Genres = []string{"Mystery"} })
	w.story(t, "Two", func(s *spec.NewFanfic) { s.Relations.Genres = []string{"Mystery"}; s.Language = "es" })
	w.story(t, "Three", func(s *spec.NewFanfic) { s.Status = "complete" })

	filter := w.filter()
	filter.WithFacets = true
	filter.Limit = 1

	// when
	rows, total, facets, err := w.repos.Fanfic.List(ctx, filter)

	// then
	require.NoError(t, err)
	assert.Len(t, rows, 1)
	assert.Equal(t, 3, total)
	require.NotNil(t, facets)
	assert.Equal(t, map[string]int{"en": 2, "es": 1}, facets.Language)
	assert.Equal(t, map[string]int{"Mystery": 2}, facets.Genre)
	assert.Equal(t, map[string]int{"in_progress": 2, "complete": 1}, facets.Status)
	assert.Equal(t, map[string]int{w.category.String(): 3}, facets.Category)
	assert.Equal(t, map[string]int{"under-1k": 3, "under-5k": 3}, facets.Length)
}

func TestFanficDAO_ListSortsByWhatTheReaderAsked(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	short := w.story(t, "Short", func(s *spec.NewFanfic) { s.FirstChapter = &spec.NewChapter{Body: "a", WordCount: 10} })
	long := w.story(t, "Long", func(s *spec.NewFanfic) { s.FirstChapter = &spec.NewChapter{Body: "a", WordCount: 5000} })
	_, err := w.repos.DB().ExecContext(ctx, `UPDATE fanfics SET updated_at = NOW() - INTERVAL '1 day' WHERE id = $1`, long)
	require.NoError(t, err)

	byWords := w.filter()
	byWords.Sort = "words"

	// when
	updatedRows, _, _, updatedErr := w.repos.Fanfic.List(ctx, w.filter())
	wordRows, _, _, wordErr := w.repos.Fanfic.List(ctx, byWords)

	// then
	require.NoError(t, updatedErr)
	require.NoError(t, wordErr)
	assert.Equal(t, []uuid.UUID{short, long}, []uuid.UUID{updatedRows[0].ID, updatedRows[1].ID})
	assert.Equal(t, []uuid.UUID{long, short}, []uuid.UUID{wordRows[0].ID, wordRows[1].ID})
}

func TestFanficDAO_UpdateFromDraftMarksTheFirstPublication(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Draft", func(s *spec.NewFanfic) { s.Status = "draft" })

	update := spec.FanficUpdate{ID: id, UserID: w.author, FanficFields: spec.FanficFields{
		Title: "Draft", Rating: "general", Language: "en", Status: "in_progress", Visibility: "public",
	}}

	// when
	first, firstErr := w.repos.Fanfic.Update(ctx, update)
	again, againErr := w.repos.Fanfic.Update(ctx, update)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, againErr)
	assert.True(t, first)
	assert.False(t, again)
	got, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	assert.NotNil(t, got.PublishedAt)
}

func TestFanficRepository_DeleteChapterRenumbersTheRestAndRecountsWords(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Three chapters", func(s *spec.NewFanfic) { s.FirstChapter = &spec.NewChapter{Title: "One", Body: "a", WordCount: 100} })
	second, err := w.repos.Fanfic.CreateChapterWithCount(ctx, spec.NewChapter{FanficID: id, Title: "Two", Body: "b", WordCount: 200})
	require.NoError(t, err)
	_, err = w.repos.Fanfic.CreateChapterWithCount(ctx, spec.NewChapter{FanficID: id, Title: "Three", Body: "c", WordCount: 300})
	require.NoError(t, err)

	// when
	err = w.repos.Fanfic.DeleteChapterWithCount(ctx, second)

	// then there is no gap, so the reader's next chapter still exists
	require.NoError(t, err)
	chapters, err := w.repos.Fanfic.ListChapters(ctx, id)
	require.NoError(t, err)
	require.Len(t, chapters, 2)
	assert.Equal(t, []int{1, 2}, []int{chapters[0].ChapterNum, chapters[1].ChapterNum})
	assert.Equal(t, "Three", chapters[1].Title)
	got, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, 400, got.WordCount)
	assert.Equal(t, 2, got.ChapterCount)
}

func TestFanficRepository_RecordViewCountsEachViewerOnce(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Viewed", nil)

	// when
	first, firstErr := w.repos.Fanfic.RecordView(ctx, spec.ViewRecord{TargetID: id, ViewerHash: "a"})
	again, againErr := w.repos.Fanfic.RecordView(ctx, spec.ViewRecord{TargetID: id, ViewerHash: "a"})
	other, otherErr := w.repos.Fanfic.RecordView(ctx, spec.ViewRecord{TargetID: id, ViewerHash: "b"})

	// then
	require.NoError(t, firstErr)
	require.NoError(t, againErr)
	require.NoError(t, otherErr)
	assert.True(t, first)
	assert.False(t, again)
	assert.True(t, other)
	got, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, 2, got.ViewCount)
}

func TestFanficDAO_DeleteViewsBeforePrunesOnlyOldRows(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Viewed", nil)
	_, err := w.repos.Fanfic.RecordView(ctx, spec.ViewRecord{TargetID: id, ViewerHash: "old"})
	require.NoError(t, err)
	_, err = w.repos.DB().ExecContext(ctx, `UPDATE fanfic_views SET viewed_at = NOW() - INTERVAL '3 days'`)
	require.NoError(t, err)
	_, err = w.repos.Fanfic.RecordView(ctx, spec.ViewRecord{TargetID: id, ViewerHash: "new"})
	require.NoError(t, err)

	// when
	pruned, err := w.repos.Fanfic.DeleteViewsBefore(ctx, time.Now().Add(-24*time.Hour))

	// then the view count is kept, only the dedupe rows go
	require.NoError(t, err)
	assert.Equal(t, int64(1), pruned)
	got, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, 2, got.ViewCount)
}
