package dao_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var allRatings = []string{"general", "teen", "mature", "explicit", "not_rated"}

const backdated = "2020-01-01T00:00:00Z"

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

func (w storyWorld) backdate(t *testing.T, id uuid.UUID) {
	t.Helper()

	_, err := w.repos.DB().ExecContext(context.Background(), `UPDATE fanfics SET updated_at = $2, edited_at = $2 WHERE id = $1`, id, backdated)
	require.NoError(t, err)
}

func (w storyWorld) filter() spec.FanficListFilter {
	return spec.FanficListFilter{
		Reader:     spec.Reader{ID: uuid.New()},
		CategoryID: &w.category,
		Ratings:    allRatings,
		Sort:       "updated",
		Limit:      20,
	}
}

func titles(rows []model.FanficSummary) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Title)
	}

	return out
}

func pair(s *spec.NewFanfic, pairing spec.FanficPairingChoice, ids ...uuid.UUID) {
	for _, id := range ids {
		index := slices.IndexFunc(s.Relations.Characters, func(c spec.FanficCharacterChoice) bool { return c.CharacterID == id })
		if index < 0 {
			index = len(s.Relations.Characters)
			s.Relations.Characters = append(s.Relations.Characters, spec.FanficCharacterChoice{CharacterID: id})
		}

		pairing.Members = append(pairing.Members, index)
	}

	s.Relations.Pairings = append(s.Relations.Pairings, pairing)
}

func paired(ids ...uuid.UUID) func(*spec.NewFanfic) {
	return func(s *spec.NewFanfic) {
		pair(s, spec.FanficPairingChoice{Kind: model.PairingRomantic}, ids...)
	}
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
	anonymous.Reader = spec.Reader{}

	author := w.filter()
	author.Reader = spec.Reader{ID: w.author}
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

func TestFanficDAO_ListLeavesUnlistedStoriesOutForEveryoneButTheWriter(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Public", nil)
	link := w.story(t, "Link only", func(s *spec.NewFanfic) { s.Visibility = "unlisted" })

	visitor := w.filter()
	visitor.Reader = spec.Reader{}

	writer := w.filter()
	writer.Reader = spec.Reader{ID: w.author}

	shelf := w.filter()
	shelf.IDs = []uuid.UUID{link}
	shelf.KeepUnlisted = true

	// when
	visitorRows, _, _, visitorErr := w.repos.Fanfic.List(ctx, visitor)
	memberRows, memberTotal, _, memberErr := w.repos.Fanfic.List(ctx, w.filter())
	writerRows, _, _, writerErr := w.repos.Fanfic.List(ctx, writer)
	shelfRows, _, _, shelfErr := w.repos.Fanfic.List(ctx, shelf)

	// then
	require.NoError(t, visitorErr)
	require.NoError(t, memberErr)
	require.NoError(t, writerErr)
	require.NoError(t, shelfErr)
	assert.Equal(t, []string{"Public"}, titles(visitorRows))
	assert.Equal(t, []string{"Public"}, titles(memberRows))
	assert.Equal(t, 1, memberTotal)
	assert.ElementsMatch(t, []string{"Public", "Link only"}, titles(writerRows))
	assert.Equal(t, []string{"Link only"}, titles(shelfRows))
}

func TestFanficDAO_AWritersOwnListLeavesTheirAnonymousStoriesOutForOthers(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Signed", nil)
	w.story(t, "Unsigned", func(s *spec.NewFanfic) { s.Anonymous = true })

	byWriter := w.filter()
	byWriter.CategoryID = nil
	byWriter.AuthorID = &w.author

	asWriter := byWriter
	asWriter.Reader = spec.Reader{ID: w.author}

	// when
	othersRows, _, _, othersErr := w.repos.Fanfic.List(ctx, byWriter)
	writerRows, _, _, writerErr := w.repos.Fanfic.List(ctx, asWriter)
	fandomRows, _, _, fandomErr := w.repos.Fanfic.List(ctx, w.filter())

	// then the fandom still lists it, marked anonymous, but nothing ties it to the writer
	require.NoError(t, othersErr)
	require.NoError(t, writerErr)
	require.NoError(t, fandomErr)
	assert.Equal(t, []string{"Signed"}, titles(othersRows))
	assert.ElementsMatch(t, []string{"Signed", "Unsigned"}, titles(writerRows))
	assert.ElementsMatch(t, []string{"Signed", "Unsigned"}, titles(fandomRows))
	for _, row := range fandomRows {
		assert.Equal(t, row.Title == "Unsigned", row.Anonymous, row.Title)
	}
}

func TestFanficDAO_ListsOnlyTheStoriesWithNoFandomIncludingOnesThatLostTheirs(t *testing.T) {
	// given a story with no fandom, one in GOSICK, and one taken out of GOSICK
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Poems", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = nil })
	w.story(t, "Filed", nil)
	unfiled := w.story(t, "Unfiled", nil)
	w.exec(t, `DELETE FROM fanfic_categories WHERE fanfic_id = $1`, unfiled)

	filter := w.filter()
	filter.CategoryID = nil
	filter.NoFandom = true

	// when
	rows, total, _, err := w.repos.Fanfic.List(ctx, filter)

	// then
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Poems", "Unfiled"}, titles(rows))
	assert.Equal(t, 2, total)
}

func TestFanficDAO_CountHiddenCountsTheStoriesTheRatingLeavesOut(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	for _, rating := range allRatings {
		w.story(t, rating, func(s *spec.NewFanfic) { s.Rating = rating })
	}
	w.story(t, "Members only mature", func(s *spec.NewFanfic) {
		s.Rating = "mature"
		s.Visibility = "registered"
	})

	visitor := w.filter()
	visitor.Reader = spec.Reader{}
	visitor.Ratings = []string{"general", "teen"}

	member := w.filter()
	member.Ratings = []string{"general", "teen"}

	everything := w.filter()

	// when
	visitorHidden, visitorErr := w.repos.Fanfic.CountHidden(ctx, visitor)
	memberHidden, memberErr := w.repos.Fanfic.CountHidden(ctx, member)
	nothingHidden, everythingErr := w.repos.Fanfic.CountHidden(ctx, everything)

	// then members-only stories stay out of a visitor's count, as they stay out of their list
	require.NoError(t, visitorErr)
	require.NoError(t, memberErr)
	require.NoError(t, everythingErr)
	assert.Equal(t, 3, visitorHidden)
	assert.Equal(t, 4, memberHidden)
	assert.Zero(t, nothingHidden)
}

func TestFanficDAO_CountHiddenCountsWhatAReadersHideMatureSettingLeavesOut(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	for _, rating := range allRatings {
		w.story(t, rating, func(s *spec.NewFanfic) { s.Rating = rating })
	}
	own := daotest.PublishedFanfic(reader.ID, "Their own explicit story", spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}})
	own.Rating = "explicit"
	daotest.CreateFanfic(t, w.repos, own)

	filter := w.filter()
	filter.Reader = spec.Reader{ID: reader.ID, HidesMature: true}

	// when
	hidden, err := w.repos.Fanfic.CountHidden(ctx, filter)
	rows, total, _, listErr := w.repos.Fanfic.List(ctx, filter)

	// then their own story is never hidden from them
	require.NoError(t, err)
	require.NoError(t, listErr)
	assert.Equal(t, 2, hidden)
	assert.Equal(t, 4, total)
	assert.ElementsMatch(t, []string{"general", "teen", "not_rated", "Their own explicit story"}, titles(rows))
}

func TestFanficDAO_ListShowsOnlyTheReadersLanguagesButAlwaysTheirOwnStories(t *testing.T) {
	// given an English and a German story, and a Japanese story by the reader
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	w.story(t, "English", func(s *spec.NewFanfic) { s.Language = "en" })
	w.story(t, "German", func(s *spec.NewFanfic) { s.Language = "de" })
	own := daotest.PublishedFanfic(reader.ID, "Their own Japanese story", spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}})
	own.Language = "ja"
	daotest.CreateFanfic(t, w.repos, own)

	filter := w.filter()
	filter.Reader = spec.Reader{ID: reader.ID, Languages: []string{"en"}}

	// when
	rows, total, _, listErr := w.repos.Fanfic.List(ctx, filter)
	hidden, hiddenErr := w.repos.Fanfic.CountHidden(ctx, filter)

	// then the German story is hidden and counted as hidden
	require.NoError(t, listErr)
	require.NoError(t, hiddenErr)
	assert.ElementsMatch(t, []string{"English", "Their own Japanese story"}, titles(rows))
	assert.Equal(t, 2, total)
	assert.Equal(t, 1, hidden)
}

func TestFanficDAO_ListPairingMeansTheChosenCharactersShareAPairingGroup(t *testing.T) {
	// given one story pairing Victorique with Kazuya and another that only has them both in it
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Together", paired(w.victorique, w.kazuya))
	w.story(t, "Side by side", func(s *spec.NewFanfic) {
		paired(w.victorique, w.avril)(s)
		s.Relations.Characters = append(s.Relations.Characters, single(w.kazuya)...)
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

func TestFanficDAO_ListPairingFindsTheShipWhicheverWayRoundTheReaderAsks(t *testing.T) {
	// given a story tagged Victorique x Kazuya
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Together", paired(w.victorique, w.kazuya))
	w.story(t, "Apart", func(s *spec.NewFanfic) { s.Relations.Characters = single(w.victorique, w.kazuya) })

	asTagged := w.filter()
	asTagged.Characters = [4]*uuid.UUID{&w.victorique, &w.kazuya}
	asTagged.Pairing = true

	reversed := w.filter()
	reversed.Characters = [4]*uuid.UUID{&w.kazuya, &w.victorique}
	reversed.Pairing = true

	withoutReversed := w.filter()
	withoutReversed.WithoutChars = [2]*uuid.UUID{&w.kazuya, &w.victorique}
	withoutReversed.WithoutPairing = true

	// when
	taggedRows, _, _, taggedErr := w.repos.Fanfic.List(ctx, asTagged)
	reversedRows, _, _, reversedErr := w.repos.Fanfic.List(ctx, reversed)
	withoutRows, _, _, withoutErr := w.repos.Fanfic.List(ctx, withoutReversed)

	// then Kazuya x Victorique finds it and leaves it out just the same
	require.NoError(t, taggedErr)
	require.NoError(t, reversedErr)
	require.NoError(t, withoutErr)
	assert.Equal(t, []string{"Together"}, titles(taggedRows))
	assert.Equal(t, []string{"Together"}, titles(reversedRows))
	assert.Equal(t, []string{"Apart"}, titles(withoutRows))
}

func TestFanficDAO_ListPairingFindsAThreeWayShipWhateverOrderItWasTaggedIn(t *testing.T) {
	// given two three-way ships of the same characters, tagged in different orders
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "First", paired(w.victorique, w.kazuya, w.avril))
	w.story(t, "Second", paired(w.avril, w.kazuya, w.victorique))
	w.story(t, "Pair only", func(s *spec.NewFanfic) {
		paired(w.victorique, w.kazuya)(s)
		s.Relations.Characters = append(s.Relations.Characters, single(w.avril)...)
	})

	pairs := [][2]uuid.UUID{
		{w.victorique, w.kazuya},
		{w.kazuya, w.victorique},
		{w.avril, w.victorique},
		{w.kazuya, w.avril},
	}
	whole := w.filter()
	whole.Characters = [4]*uuid.UUID{&w.avril, &w.kazuya, &w.kazuya, &w.victorique}
	whole.Pairing = true

	// when
	wholeRows, _, _, wholeErr := w.repos.Fanfic.List(ctx, whole)

	// then each pair from the ship finds both stories, in either order
	for _, pair := range pairs {
		filter := w.filter()
		filter.Characters = [4]*uuid.UUID{&pair[0], &pair[1]}
		filter.Pairing = true

		rows, _, _, err := w.repos.Fanfic.List(ctx, filter)
		require.NoError(t, err)
		assert.Subset(t, titles(rows), []string{"First", "Second"})
	}

	// then asking for all three together finds only the three-way ships
	require.NoError(t, wholeErr)
	assert.ElementsMatch(t, []string{"First", "Second"}, titles(wholeRows))
}

func TestFanficDAO_ListPairingNarrowsToItsTypeAndToMainPairings(t *testing.T) {
	// given Victorique and Kazuya as a main romance, a side romance, a main friendship and another kind
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Main romance", paired(w.victorique, w.kazuya))
	w.story(t, "Side romance", func(s *spec.NewFanfic) {
		pair(s, spec.FanficPairingChoice{Kind: model.PairingRomantic}, w.avril, w.grevil)
		pair(s, spec.FanficPairingChoice{Kind: model.PairingRomantic, Side: true}, w.victorique, w.kazuya)
	})
	w.story(t, "Friendship", func(s *spec.NewFanfic) {
		pair(s, spec.FanficPairingChoice{Kind: model.PairingPlatonic}, w.kazuya, w.victorique)
	})
	w.story(t, "Rivals", func(s *spec.NewFanfic) {
		pair(s, spec.FanficPairingChoice{Kind: model.PairingOther}, w.kazuya, w.victorique)
	})

	romantic := w.filter()
	romantic.Characters = [4]*uuid.UUID{&w.victorique, &w.kazuya}
	romantic.Pairing = true
	romantic.PairingKind = model.PairingRomantic

	mainRomance := romantic
	mainRomance.MainPairing = true

	platonic := romantic
	platonic.PairingKind = model.PairingPlatonic

	other := romantic
	other.PairingKind = model.PairingOther

	// when
	romanticRows, _, _, romanticErr := w.repos.Fanfic.List(ctx, romantic)
	mainRows, _, _, mainErr := w.repos.Fanfic.List(ctx, mainRomance)
	platonicRows, _, _, platonicErr := w.repos.Fanfic.List(ctx, platonic)
	otherRows, _, _, otherErr := w.repos.Fanfic.List(ctx, other)

	// then
	require.NoError(t, romanticErr)
	require.NoError(t, mainErr)
	require.NoError(t, platonicErr)
	require.NoError(t, otherErr)
	assert.ElementsMatch(t, []string{"Main romance", "Side romance"}, titles(romanticRows))
	assert.Equal(t, []string{"Main romance"}, titles(mainRows))
	assert.Equal(t, []string{"Friendship"}, titles(platonicRows))
	assert.Equal(t, []string{"Rivals"}, titles(otherRows))
}

func TestFanficDAO_ListPairingKindWithoutTwoCharactersNarrowsNothing(t *testing.T) {
	// given a romance and a story with no relationship
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Romance", paired(w.victorique, w.kazuya))
	w.story(t, "Alone", func(s *spec.NewFanfic) { s.Relations.Characters = single(w.avril) })

	filter := w.filter()
	filter.Pairing = true
	filter.PairingKind = model.PairingOther
	filter.Characters = [4]*uuid.UUID{&w.victorique}

	// when
	rows, _, _, err := w.repos.Fanfic.List(ctx, filter)

	// then the one character still narrows, and the kind waits for a second one
	require.NoError(t, err)
	assert.Equal(t, []string{"Romance"}, titles(rows))
}

func TestFanficDAO_ListWithoutPairingLeavesOutOnlyThePairing(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Together", paired(w.victorique, w.grevil))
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

func TestFanficDAO_ListByRelevanceKeepsTheOrderOfTheMatchedIDs(t *testing.T) {
	// given search ranked third, then first, then second
	w := newStoryWorld(t)
	ctx := context.Background()
	first := w.story(t, "First", nil)
	second := w.story(t, "Second", nil)
	third := w.story(t, "Third", nil)

	filter := w.filter()
	filter.Sort = "relevance"
	filter.IDs = []uuid.UUID{third, first, second}

	// when
	rows, _, _, err := w.repos.Fanfic.List(ctx, filter)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"Third", "First", "Second"}, titles(rows))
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

	update := spec.FanficUpdate{
		ID:         id,
		UserID:     w.author,
		Title:      "Draft",
		Rating:     "general",
		Language:   "en",
		Status:     "in_progress",
		Visibility: "public",
	}

	// when
	first, firstErr := w.repos.Fanfic.Update(ctx, update)
	again, againErr := w.repos.Fanfic.Update(ctx, update)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, againErr)
	assert.True(t, first.FirstPublished)
	assert.False(t, again.FirstPublished)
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
	_, err = w.repos.Fanfic.DeleteChapterWithCount(ctx, second)

	// then there is no gap, so the reader's next chapter still exists
	require.NoError(t, err)
	got, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	require.Len(t, got.Chapters, 2)
	assert.Equal(t, []int{1, 2}, []int{got.Chapters[0].ChapterNum, got.Chapters[1].ChapterNum})
	assert.Equal(t, "Three", got.Chapters[1].Title)
	assert.Equal(t, 400, got.WordCount)
	assert.Equal(t, 2, got.ChapterCount)
}

func TestFanficRepository_StoryPicturesGoWhenTheirChapterOrStoryDropsThem(t *testing.T) {
	// given two pictures the writer has uploaded, one placed in the first chapter
	w := newStoryWorld(t)
	ctx := context.Background()
	placed, spare := "/uploads/story-images/placed_1.webp", "/uploads/story-images/spare_1.webp"
	require.NoError(t, w.repos.Fanfic.AddUnusedImage(ctx, spec.FanficImageUpload{URL: placed, UserID: w.author}))
	require.NoError(t, w.repos.Fanfic.AddUnusedImage(ctx, spec.FanficImageUpload{URL: spare, UserID: w.author}))
	id := w.story(t, "Illustrated", func(s *spec.NewFanfic) {
		s.FirstChapter = &spec.NewChapter{AuthorID: w.author, Title: "One", Body: "<p>a</p>", Images: []string{placed}, WaitingPictures: 2, WordCount: 1}
	})
	story, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	chapter := story.Chapters[0].ID
	assert.Equal(t, 2, story.Chapters[0].WaitingPictures)

	// then the placed picture follows its story and the other stays the writer's
	uses, err := w.repos.Fanfic.ListImageUses(ctx, placed)
	require.NoError(t, err)
	assert.Equal(t, []model.FanficImageUse{{AuthorID: w.author, Status: story.Status, Visibility: story.Visibility}}, uses)
	uses, err = w.repos.Fanfic.ListImageUses(ctx, spare)
	require.NoError(t, err)
	assert.Equal(t, []model.FanficImageUse{{AuthorID: w.author, Status: "", Visibility: "", Unused: true}}, uses)

	// when the writer swaps the pictures round
	removed, err := w.repos.Fanfic.UpdateChapterWithCount(ctx, spec.ChapterUpdate{ID: chapter, FanficID: id, AuthorID: w.author, Title: "One", Body: "<p>a</p>", Images: []string{spare}, WordCount: 1})

	// then the removed picture is handed back to be deleted and is no longer anyone's
	require.NoError(t, err)
	assert.Equal(t, []string{placed}, removed)
	updated, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, 0, updated.Chapters[0].WaitingPictures)
	uses, err = w.repos.Fanfic.ListImageUses(ctx, placed)
	require.NoError(t, err)
	assert.Empty(t, uses)
	uses, err = w.repos.Fanfic.ListImageUses(ctx, spare)
	require.NoError(t, err)
	assert.Equal(t, []model.FanficImageUse{{AuthorID: w.author, Status: story.Status, Visibility: story.Visibility}}, uses)

	// when the story is deleted
	deleted, err := w.repos.Fanfic.DeleteFanfic(ctx, spec.FanficDelete{ID: id, UserID: w.author})

	// then its picture is handed back to be deleted with it
	require.NoError(t, err)
	assert.Contains(t, deleted, spare)
}

func TestFanficRepository_APictureTwoChaptersShareIsKeptUntilTheLastOneDropsIt(t *testing.T) {
	// given one picture copied into a chapter of each of two stories
	w := newStoryWorld(t)
	ctx := context.Background()
	shared := "/uploads/story-images/shared_1.webp"
	require.NoError(t, w.repos.Fanfic.AddUnusedImage(ctx, spec.FanficImageUpload{URL: shared, UserID: w.author}))
	first := w.story(t, "First", func(s *spec.NewFanfic) {
		s.FirstChapter = &spec.NewChapter{AuthorID: w.author, Title: "One", Body: "<p>a</p>", Images: []string{shared}, WordCount: 1}
	})
	second := w.story(t, "Second", func(s *spec.NewFanfic) {
		s.FirstChapter = &spec.NewChapter{AuthorID: w.author, Title: "One", Body: "<p>a</p>", Images: []string{shared}, WordCount: 1}
	})
	secondStory, err := w.repos.Fanfic.GetByID(ctx, second)
	require.NoError(t, err)

	// when the picture is taken out of one and the other story is deleted
	removed, err := w.repos.Fanfic.UpdateChapterWithCount(ctx, spec.ChapterUpdate{ID: secondStory.Chapters[0].ID, FanficID: second, AuthorID: w.author, Title: "One", Body: "<p>a</p>", WordCount: 1})
	require.NoError(t, err)
	deleted, err := w.repos.Fanfic.DeleteFanfic(ctx, spec.FanficDelete{ID: first, UserID: w.author})

	// then the picture is kept while one chapter still shows it, and handed back once none does
	require.NoError(t, err)
	assert.Empty(t, removed)
	assert.Contains(t, deleted, shared)
}

func TestFanficRepository_UnsavedPicturesExpireAfterTheirDay(t *testing.T) {
	// given a picture never saved into anything and one saved into a chapter
	w := newStoryWorld(t)
	ctx := context.Background()
	unsaved, saved := "/uploads/story-images/unsaved_1.webp", "/uploads/story-images/saved_1.webp"
	require.NoError(t, w.repos.Fanfic.AddUnusedImage(ctx, spec.FanficImageUpload{URL: unsaved, UserID: w.author}))
	require.NoError(t, w.repos.Fanfic.AddUnusedImage(ctx, spec.FanficImageUpload{URL: saved, UserID: w.author}))
	w.story(t, "Kept", func(s *spec.NewFanfic) {
		s.Status = model.FanficStatusDraft
		s.FirstChapter = &spec.NewChapter{AuthorID: w.author, Title: "One", Body: "<p>a</p>", Images: []string{saved}, WordCount: 1}
	})

	// when the day has not passed, then when it has
	early, err := w.repos.Fanfic.ExpireUnusedImages(ctx, time.Now().Add(-24*time.Hour))
	require.NoError(t, err)
	late, err := w.repos.Fanfic.ExpireUnusedImages(ctx, time.Now().Add(time.Minute))

	// then only the unsaved picture goes, and the one saved in a draft stays
	require.NoError(t, err)
	assert.Empty(t, early)
	assert.Equal(t, []string{unsaved}, late)
	referenced, err := w.repos.Upload.GetAllReferencedFiles()
	require.NoError(t, err)
	assert.Contains(t, referenced, saved)
	assert.NotContains(t, referenced, unsaved)
}

func TestFanficRepository_AStaffPictureGoesWithTheStoryAndOthersCannotClaimPictures(t *testing.T) {
	// given a staff member's picture placed in a writer's chapter, and a stranger
	w := newStoryWorld(t)
	ctx := context.Background()
	staff := daotest.CreateUser(t, w.repos).ID
	stranger := daotest.CreateUser(t, w.repos).ID
	picture := "/uploads/story-images/staff_1.webp"
	require.NoError(t, w.repos.Fanfic.AddUnusedImage(ctx, spec.FanficImageUpload{URL: picture, UserID: staff}))
	id := w.story(t, "Edited", func(s *spec.NewFanfic) {
		s.FirstChapter = &spec.NewChapter{AuthorID: w.author, Title: "One", Body: "<p>a</p>", WordCount: 1}
	})
	story, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	_, err = w.repos.Fanfic.UpdateChapterWithCount(ctx, spec.ChapterUpdate{ID: story.Chapters[0].ID, FanficID: id, AuthorID: w.author, EditorID: staff, Title: "One", Body: "<p>a</p>", Images: []string{picture}, WordCount: 1})
	require.NoError(t, err)

	// when
	ownedByWriter, err := w.repos.Fanfic.ListOwnedImages(ctx, spec.ImageOwnership{OwnerIDs: []uuid.UUID{w.author}, URLs: []string{picture}})
	require.NoError(t, err)
	ownedByStranger, err := w.repos.Fanfic.ListOwnedImages(ctx, spec.ImageOwnership{OwnerIDs: []uuid.UUID{stranger}, URLs: []string{picture}})
	require.NoError(t, err)
	expired, err := w.repos.Fanfic.ExpireUnusedImages(ctx, time.Now().Add(time.Minute))
	require.NoError(t, err)
	deleted, err := w.repos.Fanfic.DeleteFanfic(ctx, spec.FanficDelete{ID: id, UserID: w.author})

	// then the picture is the writer's now, never the stranger's, does not expire, and goes with the story
	require.NoError(t, err)
	assert.Equal(t, []string{picture}, ownedByWriter)
	assert.Empty(t, ownedByStranger)
	assert.Empty(t, expired)
	assert.Contains(t, deleted, picture)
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

func TestFanficDAO_ListReadingProgressNewestFirstForThatReaderOnly(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	other := daotest.CreateUser(t, w.repos)
	first := w.storyWithChapters(t, "Read first", 4)
	second := w.storyWithChapters(t, "Read second", 2)
	_, err := w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: first, ChapterNum: 3})
	require.NoError(t, err)
	_, err = w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: second, ChapterNum: 1})
	require.NoError(t, err)
	_, err = w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: other.ID, FanficID: first, ChapterNum: 9})
	require.NoError(t, err)
	_, err = w.repos.DB().ExecContext(ctx, `UPDATE fanfic_reading_progress SET updated_at = NOW() - INTERVAL '1 day' WHERE fanfic_id = $1`, first)
	require.NoError(t, err)

	// when
	rows, err := w.repos.Fanfic.ListReadingProgress(ctx, spec.ReadingProgressList{UserID: reader.ID, Limit: 10})

	// then
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, second, rows[0].FanficID)
	assert.Equal(t, first, rows[1].FanficID)
	assert.Equal(t, 3, rows[1].ChapterNumber)
	assert.Equal(t, 2, rows[1].ReadThrough)
	assert.NotEmpty(t, rows[1].UpdatedAt)
}

func TestFanficDAO_ListReadingProgressLeavesOutFinishedStories(t *testing.T) {
	// given a finished story the reader went back to an earlier chapter of
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	finished := w.storyWithChapters(t, "Finished", 3)
	partway := w.storyWithChapters(t, "Partway", 3)
	_, err := w.repos.Fanfic.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: finished, ChapterNum: 3})
	require.NoError(t, err)
	_, err = w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: finished, ChapterNum: 1})
	require.NoError(t, err)
	_, err = w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: partway, ChapterNum: 2})
	require.NoError(t, err)

	// when
	rows, err := w.repos.Fanfic.ListReadingProgress(ctx, spec.ReadingProgressList{UserID: reader.ID, Limit: 10})

	// then
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, partway, rows[0].FanficID)
}

func (w storyWorld) storyWithChapters(t *testing.T, title string, chapters int) uuid.UUID {
	t.Helper()

	id := w.story(t, title, func(s *spec.NewFanfic) { s.FirstChapter = &spec.NewChapter{Title: "One", Body: "a", WordCount: 100} })
	for range chapters - 1 {
		_, err := w.repos.Fanfic.CreateChapterWithCount(context.Background(), spec.NewChapter{FanficID: id, Title: "More", Body: "b", WordCount: 100})
		require.NoError(t, err)
	}

	return id
}

func TestFanficDAO_OpeningAChapterCountsTheOnesBeforeItReadAndNeverUnticksAny(t *testing.T) {
	// given a reader who has reached chapter 5
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	id := w.story(t, "Reread", nil)
	_, err := w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 5})
	require.NoError(t, err)

	// when they go back to chapter 2
	got, err := w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 2})

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, got.ChapterNumber)
	assert.Equal(t, 4, got.ReadThrough)
}

func TestFanficDAO_MarkReadThroughOnlyAddsTicksAndKeepsThePlace(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	id := w.story(t, "Marked", nil)
	first, err := w.repos.Fanfic.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 3})
	require.NoError(t, err)
	_, err = w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 4})
	require.NoError(t, err)

	// when
	got, err := w.repos.Fanfic.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 1})

	// then a story marked without being opened starts at the chapter marked
	require.NoError(t, err)
	assert.Equal(t, 3, first.ChapterNumber)
	assert.Equal(t, 3, first.ReadThrough)
	assert.Equal(t, 4, got.ChapterNumber)
	assert.Equal(t, 3, got.ReadThrough)
}

func TestFanficDAO_MarkUnreadFromUnticksThatChapterAndEveryOneAfterIt(t *testing.T) {
	// given a reader on chapter 6 with five chapters ticked
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	id := w.story(t, "Unticked", nil)
	_, err := w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 6})
	require.NoError(t, err)

	// when
	got, err := w.repos.Fanfic.MarkUnreadFrom(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 3})

	// then their place moves back to the first unread chapter
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 3, got.ChapterNumber)
	assert.Equal(t, 2, got.ReadThrough)
}

func TestFanficDAO_MarkUnreadFromKeepsAnEarlierPlace(t *testing.T) {
	// given a reader who read up to chapter 4 and went back to chapter 2
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	id := w.story(t, "Earlier", nil)
	_, err := w.repos.Fanfic.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 4})
	require.NoError(t, err)
	_, err = w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 2})
	require.NoError(t, err)

	// when
	got, err := w.repos.Fanfic.MarkUnreadFrom(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 3})

	// then
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 2, got.ChapterNumber)
	assert.Equal(t, 2, got.ReadThrough)
}

func TestFanficDAO_MarkUnreadFromLeavesAStoryNeverReadAlone(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	id := w.story(t, "Never read", nil)

	// when
	got, err := w.repos.Fanfic.MarkUnreadFrom(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 1})

	// then
	require.NoError(t, err)
	assert.Nil(t, got)
	saved, err := w.repos.Fanfic.GetReadingProgress(ctx, spec.FanficUserRef{UserID: reader.ID, FanficID: id})
	require.NoError(t, err)
	assert.Nil(t, saved)
}

func TestFanficDAO_DeleteReadingProgressTakesTheStoryOffTheShelf(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	id := w.storyWithChapters(t, "Forgotten", 2)
	_, err := w.repos.Fanfic.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 1})
	require.NoError(t, err)

	// when
	err = w.repos.Fanfic.DeleteReadingProgress(ctx, spec.FanficUserRef{UserID: reader.ID, FanficID: id})

	// then
	require.NoError(t, err)
	saved, err := w.repos.Fanfic.GetReadingProgress(ctx, spec.FanficUserRef{UserID: reader.ID, FanficID: id})
	require.NoError(t, err)
	assert.Nil(t, saved)
	reading, total, _, err := w.repos.Fanfic.ListReadingShelf(ctx, spec.ReadingShelfPage{Reader: spec.Reader{ID: reader.ID}, Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, reading)
	assert.Zero(t, total)
}

func TestFanficDAO_ReadingShelfKeepsFinishedStoriesApartFromOnesInProgress(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	finished := w.storyWithChapters(t, "Finished", 2)
	partway := w.storyWithChapters(t, "Partway", 2)
	_, err := w.repos.Fanfic.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: finished, ChapterNum: 2})
	require.NoError(t, err)
	_, err = w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: partway, ChapterNum: 2})
	require.NoError(t, err)

	// when
	done, doneTotal, _, doneErr := w.repos.Fanfic.ListReadingShelf(ctx, spec.ReadingShelfPage{Reader: spec.Reader{ID: reader.ID}, Finished: true, Limit: 10})
	reading, readingTotal, _, readingErr := w.repos.Fanfic.ListReadingShelf(ctx, spec.ReadingShelfPage{Reader: spec.Reader{ID: reader.ID}, Limit: 10})

	// then
	require.NoError(t, doneErr)
	require.NoError(t, readingErr)
	require.Len(t, done, 1)
	assert.Equal(t, finished, done[0].FanficID)
	assert.Equal(t, 1, doneTotal)
	require.Len(t, reading, 1)
	assert.Equal(t, partway, reading[0].FanficID)
	assert.Equal(t, 1, reading[0].ReadThrough)
	assert.Equal(t, 1, readingTotal)
}

func TestFanficDAO_ReadingShelfSaysHowManyStoriesTheReadersFiltersHide(t *testing.T) {
	// given a reader who reads only English, partway through an English and a Spanish story
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := spec.Reader{ID: daotest.CreateUser(t, w.repos).ID, Languages: []string{"en"}}
	english := w.storyWithChapters(t, "Lamps", 2)
	spanish := w.storyWithChapters(t, "Faroles", 2)
	w.exec(t, `UPDATE fanfics SET language = 'es' WHERE id = $1`, spanish)
	for _, id := range []uuid.UUID{english, spanish} {
		_, err := w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 1})
		require.NoError(t, err)
	}

	// when
	reading, total, hidden, err := w.repos.Fanfic.ListReadingShelf(ctx, spec.ReadingShelfPage{Reader: reader, Limit: 10})

	// then
	require.NoError(t, err)
	require.Len(t, reading, 1)
	assert.Equal(t, english, reading[0].FanficID)
	assert.Equal(t, 1, total)
	assert.Equal(t, 1, hidden)
}

func TestFanficDAO_ReadingShelfMovesAFinishedStoryBackWhenAChapterIsAdded(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	id := w.storyWithChapters(t, "Ongoing", 1)
	_, err := w.repos.Fanfic.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: id, ChapterNum: 1})
	require.NoError(t, err)

	// when
	_, err = w.repos.Fanfic.CreateChapterWithCount(ctx, spec.NewChapter{FanficID: id, Title: "New", Body: "c", WordCount: 100})
	require.NoError(t, err)

	// then
	done, _, _, err := w.repos.Fanfic.ListReadingShelf(ctx, spec.ReadingShelfPage{Reader: spec.Reader{ID: reader.ID}, Finished: true, Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, done)
	reading, _, _, err := w.repos.Fanfic.ListReadingShelf(ctx, spec.ReadingShelfPage{Reader: spec.Reader{ID: reader.ID}, Limit: 10})
	require.NoError(t, err)
	require.Len(t, reading, 1)
	assert.Equal(t, id, reading[0].FanficID)
}

func TestFanficDAO_ListTellsTheViewerHowFarTheyHaveReadEachStory(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	started := w.story(t, "Started", nil)
	w.story(t, "Untouched", nil)
	_, err := w.repos.Fanfic.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: reader.ID, FanficID: started, ChapterNum: 2})
	require.NoError(t, err)
	filter := w.filter()
	filter.Reader = spec.Reader{ID: reader.ID}

	// when
	rows, _, _, err := w.repos.Fanfic.List(ctx, filter)

	// then
	require.NoError(t, err)
	reading := map[string]*model.ReadingProgress{}
	for _, row := range rows {
		reading[row.Title] = row.Reading
	}
	require.NotNil(t, reading["Started"])
	assert.Equal(t, 2, reading["Started"].ChapterNumber)
	assert.Equal(t, 1, reading["Started"].ReadThrough)
	assert.Nil(t, reading["Untouched"])
}

func TestFanficDAO_ListByIDsReturnsOnlyThoseStoriesAndNoIDsMeansNoFilter(t *testing.T) {
	// given
	w := newStoryWorld(t)
	wanted := w.story(t, "Wanted", nil)
	w.story(t, "Other", nil)
	byIDs := w.filter()
	byIDs.IDs = []uuid.UUID{wanted}

	// when
	picked, _, _, err := w.repos.Fanfic.List(context.Background(), byIDs)
	require.NoError(t, err)
	all, _, _, err := w.repos.Fanfic.List(context.Background(), w.filter())
	require.NoError(t, err)

	// then
	assert.Equal(t, []string{"Wanted"}, titles(picked))
	assert.Len(t, all, 2)
}

func TestFanficDAO_AddViewCountsAddsEachStorysQueuedHitsAndItsFandomCopy(t *testing.T) {
	// given two stories in GOSICK
	w := newStoryWorld(t)
	ctx := context.Background()
	popular := w.story(t, "Popular", nil)
	quiet := w.story(t, "Quiet", nil)

	// when
	err := w.repos.Fanfic.AddViewCounts(ctx, spec.ViewCounts{FanficIDs: []uuid.UUID{popular, quiet}, Views: []int32{3, 1}})

	// then the hits sort on the fandom page sees them too
	require.NoError(t, err)
	var views, copied int
	require.NoError(t, w.repos.DB().QueryRowContext(ctx, `
		SELECT f.view_count, fc.view_count FROM fanfics f JOIN fanfic_categories fc ON fc.fanfic_id = f.id WHERE f.id = $1`, popular).Scan(&views, &copied))
	assert.Equal(t, 3, views)
	assert.Equal(t, 3, copied)
	got, err := w.repos.Fanfic.GetByID(ctx, quiet)
	require.NoError(t, err)
	assert.Equal(t, 1, got.ViewCount)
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

func TestFanficDAO_GenresStartWithTheDefaultsAndTakeEachNewNameOnce(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()

	// when
	addErr := repos.Fanfic.CreateGenre(ctx, "Slice of Life")
	againErr := repos.Fanfic.CreateGenre(ctx, "slice of life")
	got, err := repos.Fanfic.GetGenres(ctx)

	// then
	require.NoError(t, addErr)
	assert.ErrorIs(t, againErr, daoerr.ErrConflict)
	require.NoError(t, err)
	assert.Len(t, got, 22)
	assert.Contains(t, got, "Hurt/Comfort")
	assert.Contains(t, got, "Slice of Life")
	assert.Equal(t, "Adventure", got[0])
}

func TestFanficDAO_AStoryCarriesAnyNumberOfListedGenresButNoUnlistedOne(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	many := daotest.PublishedFanfic(w.author, "Many genres", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{w.category},
		Genres:      []string{"Mystery", "Romance", "Drama", "Horror"},
	})
	unlisted := daotest.PublishedFanfic(w.author, "Unlisted genre", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{w.category},
		Genres:      []string{"Grimdark"},
	})

	// when
	id, _, manyErr := w.repos.Fanfic.CreateWithDetails(ctx, many)
	_, _, unlistedErr := w.repos.Fanfic.CreateWithDetails(ctx, unlisted)

	// then
	require.NoError(t, manyErr)
	assert.Error(t, unlistedErr)
	batch, err := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{id})
	require.NoError(t, err)
	assert.Equal(t, []string{"Mystery", "Romance", "Drama", "Horror"}, batch.Genres[id])
}

func TestFanficRepository_MakesATypedFandomAndItsCharacterWithTheStory(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := daotest.PublishedFanfic(w.author, "Lanterns", spec.FanficRelations{
		NewFandoms: []spec.NewMediaCategory{{MediaType: "anime", Name: "Lantern Keepers", CreatedBy: w.author}},
		Characters: []spec.FanficCharacterChoice{{
			New:       &spec.NewCharacter{Name: "Avril", Status: model.ReviewStatusUnreviewed, CreatedBy: w.author},
			NewFandom: new(0),
		}},
	})

	// when
	id, saved, err := w.repos.Fanfic.CreateWithDetails(ctx, story)

	// then
	require.NoError(t, err)
	require.Len(t, saved.CategoryIDs, 1)
	require.Len(t, saved.Characters, 1)
	characters, err := w.repos.Character.ListByIDs(ctx, []uuid.UUID{saved.Characters[0].CharacterID})
	require.NoError(t, err)
	require.Len(t, characters, 1)
	require.NotNil(t, characters[0].CategoryID)
	assert.Equal(t, saved.CategoryIDs[0], *characters[0].CategoryID)
	batch, err := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{id})
	require.NoError(t, err)
	require.Len(t, batch.Categories[id], 1)
	assert.Equal(t, "Lantern Keepers", batch.Categories[id][0].Name)
}

func TestFanficRepository_LeavesNoTypedFandomBehindWhenTheStoryCannotBeSaved(t *testing.T) {
	// given a story the database refuses, because its genre is not listed
	w := newStoryWorld(t)
	ctx := context.Background()
	story := daotest.PublishedFanfic(w.author, "Lanterns", spec.FanficRelations{
		Genres:     []string{"Grimdark"},
		NewFandoms: []spec.NewMediaCategory{{MediaType: "anime", Name: "Lantern Keepers", CreatedBy: w.author}},
	})

	// when
	_, _, err := w.repos.Fanfic.CreateWithDetails(ctx, story)

	// then
	require.Error(t, err)
	found, err := w.repos.Category.FindMediaByName(ctx, spec.CategoryNameLookup{Name: "Lantern Keepers"})
	require.NoError(t, err)
	assert.Equal(t, uuid.Nil, found)
}

func TestFanficRepository_MakesATypedCharacterWithTheStory(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := daotest.PublishedFanfic(w.author, "Lanterns", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{w.category},
		Characters: []spec.FanficCharacterChoice{{
			New: &spec.NewCharacter{CategoryID: &w.category, Name: "Avril", Status: model.ReviewStatusUnreviewed, CreatedBy: w.author},
		}},
	})

	// when
	id, saved, err := w.repos.Fanfic.CreateWithDetails(ctx, story)

	// then
	require.NoError(t, err)
	require.Len(t, saved.Characters, 1)
	batch, err := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{id})
	require.NoError(t, err)
	require.Len(t, batch.Characters[id], 1)
	assert.Equal(t, saved.Characters[0].CharacterID, batch.Characters[id][0].ID)
	assert.Equal(t, "Avril", batch.Characters[id][0].Name)
}

func TestFanficRepository_MakesTheWritersOwnOCWithAStoryThatHasNoFandom(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := daotest.PublishedFanfic(w.author, "A Story of Its Own", spec.FanficRelations{
		Characters: []spec.FanficCharacterChoice{{
			New: &spec.NewCharacter{Name: "Avril", IsOriginal: true, OwnerID: &w.author, Status: model.ReviewStatusReviewed, CreatedBy: w.author},
		}},
	})

	// when
	id, saved, err := w.repos.Fanfic.CreateWithDetails(ctx, story)

	// then the character has no fandom, belongs to its writer and opens on its own
	require.NoError(t, err)
	require.Len(t, saved.Characters, 1)
	made := saved.Characters[0].CharacterID

	character, err := w.repos.Character.GetByID(ctx, made)
	require.NoError(t, err)
	require.NotNil(t, character)
	assert.Nil(t, character.CategoryID)

	own, err := w.repos.Character.ListWithoutCategory(ctx, w.author)
	require.NoError(t, err)
	require.Len(t, own, 1)
	assert.Equal(t, made, own[0].ID)

	whole, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Empty(t, whole.Relations.Categories)
	require.Len(t, whole.Relations.Characters, 1)
	assert.Nil(t, whole.Relations.Characters[0].CategoryID)
}

func TestCharacterRepository_FindsTheWritersOwnOCByNameOnlyForThatWriter(t *testing.T) {
	// given the author's own OC from a story with no fandom
	w := newStoryWorld(t)
	ctx := context.Background()
	story := daotest.PublishedFanfic(w.author, "A Story of Its Own", spec.FanficRelations{
		Characters: []spec.FanficCharacterChoice{{
			New: &spec.NewCharacter{Name: "Avril", IsOriginal: true, OwnerID: &w.author, Status: model.ReviewStatusReviewed, CreatedBy: w.author},
		}},
	})
	_, saved, err := w.repos.Fanfic.CreateWithDetails(ctx, story)
	require.NoError(t, err)
	stranger := uuid.New()

	// when
	own, ownErr := w.repos.Character.FindByName(ctx, spec.CharacterNameLookup{OwnerID: &w.author, Name: "avril"})
	theirs, theirsErr := w.repos.Character.FindByName(ctx, spec.CharacterNameLookup{OwnerID: &stranger, Name: "Avril"})
	inFandom, inFandomErr := w.repos.Character.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{w.category}, Name: "Avril"})

	// then
	require.NoError(t, ownErr)
	require.NoError(t, theirsErr)
	require.NoError(t, inFandomErr)
	assert.Equal(t, saved.Characters[0].CharacterID, own)
	assert.Equal(t, uuid.Nil, theirs)
	assert.Equal(t, uuid.Nil, inFandom)
}

func TestFanficRepository_LeavesNoTypedCharacterBehindWhenTheStoryCannotBeSaved(t *testing.T) {
	// given a story the database refuses, because its genre is not listed
	w := newStoryWorld(t)
	ctx := context.Background()
	story := daotest.PublishedFanfic(w.author, "Lanterns", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{w.category},
		Genres:      []string{"Grimdark"},
		Characters: []spec.FanficCharacterChoice{{
			New: &spec.NewCharacter{CategoryID: &w.category, Name: "Avril", Status: model.ReviewStatusUnreviewed, CreatedBy: w.author},
		}},
	})

	// when
	_, _, err := w.repos.Fanfic.CreateWithDetails(ctx, story)

	// then
	require.Error(t, err)
	found, err := w.repos.Character.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{w.category}, Name: "Avril"})
	require.NoError(t, err)
	assert.Equal(t, uuid.Nil, found)
}

func TestFanficDAO_ReadsTheWholeStoryFromOneCall(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Whole", func(s *spec.NewFanfic) {
		s.Relations.Warnings = []string{"none_apply"}
		s.Relations.Genres = []string{"Romance", "Mystery"}
		s.Relations.Tags = []string{"lamps"}
		pair(s, spec.FanficPairingChoice{Kind: model.PairingRomantic}, w.kazuya, w.victorique)
		pair(s, spec.FanficPairingChoice{Kind: model.PairingPlatonic, Side: true}, w.avril, w.kazuya)
		s.FirstChapter = &spec.NewChapter{Title: "One", Body: "<p>words</p>", WordCount: 1}
	})

	// when
	got, err := w.repos.Fanfic.GetByID(ctx, id)
	whole, wholeErr := w.repos.Fanfic.LoadWhole(ctx, id)

	// then
	require.NoError(t, err)
	require.NoError(t, wholeErr)
	assert.Equal(t, []string{"none_apply"}, got.Relations.Warnings)
	assert.Equal(t, []string{"Romance", "Mystery"}, got.Relations.Genres)
	assert.Equal(t, []string{"lamps"}, got.Relations.Tags)
	require.Len(t, got.Relations.Categories, 1)
	assert.Equal(t, w.category, got.Relations.Categories[0].ID)
	require.Len(t, got.Relations.Characters, 3)
	assert.Equal(t, w.kazuya, got.Relations.Characters[0].ID)
	assert.Equal(t, &w.category, got.Relations.Characters[0].CategoryID)
	assert.Equal(t, []model.FanficPairing{
		{Kind: model.PairingRomantic, CharacterIDs: []uuid.UUID{w.kazuya, w.victorique}},
		{Kind: model.PairingPlatonic, Side: true, CharacterIDs: []uuid.UUID{w.kazuya, w.avril}},
	}, got.Relations.Pairings)
	require.Len(t, got.Chapters, 1)
	assert.Equal(t, 1, got.Chapters[0].ChapterNum)
	require.Len(t, whole.Chapters, 1)
	assert.Equal(t, "<p>words</p>", whole.Chapters[0].Body)
	assert.NotEmpty(t, whole.Chapters[0].CreatedAt)
	assert.Equal(t, got.Relations, whole.Relations)
}

func TestFanficDAO_AStoryCarriesItsWritersKudosSetting(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Lanterns", nil)

	// when
	before, beforeErr := w.repos.Fanfic.GetByID(ctx, id)
	offErr := w.repos.User.UpdateProfile(ctx, spec.UserProfileUpdate{UserID: w.author, Profile: dto.UpdateProfileRequest{
		DisplayName:       "Writer",
		DefaultProfileTab: "bookmarks",
		DMsFrom:           "nobody",
		AllowKudos:        false,
	}})
	after, afterErr := w.repos.Fanfic.GetByID(ctx, id)
	whole, wholeErr := w.repos.Fanfic.LoadWhole(ctx, id)

	// then
	require.NoError(t, beforeErr)
	require.NoError(t, offErr)
	require.NoError(t, afterErr)
	require.NoError(t, wholeErr)
	assert.True(t, before.AllowKudos)
	assert.False(t, after.AllowKudos)
	assert.False(t, whole.AllowKudos)
}

func TestFanficDAO_GetChapterTellsAMissingChapterFromAMissingStory(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "One chapter", func(s *spec.NewFanfic) {
		s.FirstChapter = &spec.NewChapter{Title: "One", Body: "<p>words</p>", WordCount: 1}
	})

	// when
	found, foundErr := w.repos.Fanfic.GetChapter(ctx, spec.FanficChapterLookup{FanficID: id, ChapterNum: 1})
	noChapter, noChapterErr := w.repos.Fanfic.GetChapter(ctx, spec.FanficChapterLookup{FanficID: id, ChapterNum: 9})
	noStory, noStoryErr := w.repos.Fanfic.GetChapter(ctx, spec.FanficChapterLookup{FanficID: uuid.New(), ChapterNum: 1})

	// then
	require.NoError(t, foundErr)
	require.NoError(t, noChapterErr)
	require.NoError(t, noStoryErr)
	require.NotNil(t, found.Chapter)
	assert.Equal(t, "<p>words</p>", found.Chapter.Body)
	assert.Equal(t, 1, found.ChapterCount)
	assert.Equal(t, w.author, found.AuthorID)
	require.NotNil(t, noChapter)
	assert.Nil(t, noChapter.Chapter)
	assert.Nil(t, noStory)
}

func TestFanficRepository_KeepsChapterNotesThroughCreateEditAndTheWholeStory(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Noted", func(s *spec.NewFanfic) {
		s.FirstChapter = &spec.NewChapter{Title: "One", Body: "<p>words</p>", NotesBefore: "Before one.", NotesAfter: "After one.", WordCount: 1}
	})
	first, err := w.repos.Fanfic.GetChapter(ctx, spec.FanficChapterLookup{FanficID: id, ChapterNum: 1})
	require.NoError(t, err)

	// when
	_, updateErr := w.repos.Fanfic.UpdateChapterWithCount(ctx, spec.ChapterUpdate{
		ID: first.Chapter.ID, FanficID: id, Title: "One", Body: "<p>more words</p>", NotesBefore: "", NotesAfter: "Changed.", WordCount: 2,
	})
	edited, editedErr := w.repos.Fanfic.GetChapter(ctx, spec.FanficChapterLookup{FanficID: id, ChapterNum: 1})
	whole, wholeErr := w.repos.Fanfic.LoadWhole(ctx, id)

	// then
	assert.Equal(t, "Before one.", first.Chapter.NotesBefore)
	assert.Equal(t, "After one.", first.Chapter.NotesAfter)
	require.NoError(t, updateErr)
	require.NoError(t, editedErr)
	assert.Empty(t, edited.Chapter.NotesBefore)
	assert.Equal(t, "Changed.", edited.Chapter.NotesAfter)
	require.NoError(t, wholeErr)
	require.Len(t, whole.Chapters, 1)
	assert.Equal(t, "Changed.", whole.Chapters[0].NotesAfter)
}

func TestFanficRepository_SavesTwentyCharactersInTheirOrder(t *testing.T) {
	// given twenty characters, past the old limit of four
	w := newStoryWorld(t)
	ctx := context.Background()
	ids := []uuid.UUID{w.victorique, w.kazuya, w.avril, w.grevil}
	for i := len(ids); i < 20; i++ {
		ids = append(ids, daotest.CreateCharacter(t, w.repos, w.category, w.author, fmt.Sprintf("Student %02d", i)))
	}

	// when
	id := w.story(t, "Full class", func(s *spec.NewFanfic) {
		paired(ids[0], ids[1])(s)
		s.Relations.Characters = append(s.Relations.Characters, single(ids[2:]...)...)
	})
	whole, err := w.repos.Fanfic.LoadWhole(ctx, id)

	// then
	require.NoError(t, err)
	require.Len(t, whole.Relations.Characters, 20)
	assert.Equal(t, "Victorique de Blois", whole.Relations.Characters[0].Name)
	assert.Equal(t, "Student 19", whole.Relations.Characters[19].Name)
}

func TestFanficDAO_FindsTheStoryAnUploadBelongsTo(t *testing.T) {
	// given a story with a cover and thumbnail
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Covered", nil)
	require.NoError(t, w.repos.Fanfic.UpdateCoverImage(ctx, spec.FanficCoverUpdate{ID: story, ImageURL: "/uploads/fanfics/cover.webp", ThumbnailURL: "/uploads/fanfics/cover-thumb.webp"}))

	// when
	byCover, coverErr := w.repos.Fanfic.GetUploadFanficID(ctx, "/uploads/fanfics/cover.webp")
	byThumbnail, thumbnailErr := w.repos.Fanfic.GetUploadFanficID(ctx, "/uploads/fanfics/cover-thumb.webp")
	_, missingErr := w.repos.Fanfic.GetUploadFanficID(ctx, "/uploads/fanfics/nobody.webp")

	// then
	require.NoError(t, coverErr)
	require.NoError(t, thumbnailErr)
	assert.Equal(t, story, byCover.ID)
	assert.Equal(t, w.author, byCover.AuthorID)
	assert.Equal(t, story, byThumbnail.ID)
	assert.ErrorIs(t, missingErr, daoerr.ErrNotFound)
}

func TestFanficDAO_ChangingTheCoverRefreshesLinkPreviewsButKeepsTheReturnedDate(t *testing.T) {
	// given a story last returned and edited in 2020
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Covered", nil)
	w.backdate(t, story)

	// when
	require.NoError(t, w.repos.Fanfic.UpdateCoverImage(ctx, spec.FanficCoverUpdate{ID: story, ImageURL: "/uploads/fanfics/cover.webp"}))
	covered, coveredErr := w.repos.Fanfic.GetByID(ctx, story)
	w.backdate(t, story)
	require.NoError(t, w.repos.Fanfic.UpdateCoverImage(ctx, spec.FanficCoverUpdate{ID: story}))
	uncovered, uncoveredErr := w.repos.Fanfic.GetByID(ctx, story)

	// then
	require.NoError(t, coveredErr)
	require.NoError(t, uncoveredErr)
	assert.Equal(t, "/uploads/fanfics/cover.webp", covered.Cover.URL)
	assert.Equal(t, backdated, covered.UpdatedAt)
	assert.Greater(t, covered.EditedAt, backdated)
	assert.Empty(t, uncovered.Cover.URL)
	assert.Equal(t, backdated, uncovered.UpdatedAt)
	assert.Greater(t, uncovered.EditedAt, backdated)
}

func TestFanficDAO_EditingAStoryKeepsItsReturnedDate(t *testing.T) {
	// given a public story last returned and edited in 2020
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Settled", nil)
	w.backdate(t, id)

	// when it is made members only
	_, err := w.repos.Fanfic.Update(ctx, spec.FanficUpdate{
		ID:         id,
		UserID:     w.author,
		Title:      "Settled",
		Rating:     "general",
		Language:   "en",
		Status:     "in_progress",
		Visibility: "registered",
	})
	got, getErr := w.repos.Fanfic.GetByID(ctx, id)

	// then
	require.NoError(t, err)
	require.NoError(t, getErr)
	assert.Equal(t, backdated, got.UpdatedAt)
	assert.Greater(t, got.EditedAt, backdated)
}

func TestFanficDAO_OpeningALinkOnlyStoryToEveryoneReturnsItToTheShelves(t *testing.T) {
	// given a link-only story last returned and edited in 2020
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Shared", func(s *spec.NewFanfic) { s.Visibility = "unlisted" })
	w.backdate(t, id)
	update := spec.FanficUpdate{
		ID:         id,
		UserID:     w.author,
		Title:      "Shared",
		Rating:     "general",
		Language:   "en",
		Status:     "in_progress",
		Visibility: "public",
	}

	// when it is made public, then saved again as public
	_, openErr := w.repos.Fanfic.Update(ctx, update)
	opened, openedErr := w.repos.Fanfic.GetByID(ctx, id)
	w.backdate(t, id)
	_, againErr := w.repos.Fanfic.Update(ctx, update)
	again, againGetErr := w.repos.Fanfic.GetByID(ctx, id)

	// then only opening it counts as posting it
	require.NoError(t, openErr)
	require.NoError(t, openedErr)
	assert.Greater(t, opened.UpdatedAt, backdated)
	require.NoError(t, againErr)
	require.NoError(t, againGetErr)
	assert.Equal(t, backdated, again.UpdatedAt)
	assert.Greater(t, again.EditedAt, backdated)
}

func TestFanficDAO_PublishingADraftReturnsItToTheShelves(t *testing.T) {
	// given a draft started in 2020
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Draft", func(s *spec.NewFanfic) { s.Status = "draft" })
	w.backdate(t, id)

	// when
	_, err := w.repos.Fanfic.Update(ctx, spec.FanficUpdate{
		ID:         id,
		UserID:     w.author,
		Title:      "Draft",
		Rating:     "general",
		Language:   "en",
		Status:     "in_progress",
		Visibility: "public",
	})
	got, getErr := w.repos.Fanfic.GetByID(ctx, id)

	// then
	require.NoError(t, err)
	require.NoError(t, getErr)
	assert.Greater(t, got.UpdatedAt, backdated)
	assert.Greater(t, got.EditedAt, backdated)
}

func TestFanficRepository_AddingAChapterReturnsTheStoryToTheShelves(t *testing.T) {
	// given a story last returned and edited in 2020
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Ongoing", func(s *spec.NewFanfic) { s.FirstChapter = &spec.NewChapter{Title: "One", Body: "a", WordCount: 1} })
	w.backdate(t, id)

	// when
	_, err := w.repos.Fanfic.CreateChapterWithCount(ctx, spec.NewChapter{FanficID: id, AuthorID: w.author, Title: "Two", Body: "b", WordCount: 1})
	got, getErr := w.repos.Fanfic.GetByID(ctx, id)

	// then
	require.NoError(t, err)
	require.NoError(t, getErr)
	assert.Greater(t, got.UpdatedAt, backdated)
	assert.Greater(t, got.EditedAt, backdated)
}

func TestFanficRepository_EditingAChapterReturnsTheStoryOnlyWhenShownAsAnUpdate(t *testing.T) {
	// given a story last returned and edited in 2020
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Revised", func(s *spec.NewFanfic) { s.FirstChapter = &spec.NewChapter{Title: "One", Body: "a", WordCount: 1} })
	first, err := w.repos.Fanfic.GetChapter(ctx, spec.FanficChapterLookup{FanficID: id, ChapterNum: 1})
	require.NoError(t, err)
	edit := spec.ChapterUpdate{ID: first.Chapter.ID, FanficID: id, AuthorID: w.author, EditorID: w.author, Title: "One", Body: "<p>a typo fixed</p>", WordCount: 3}
	w.backdate(t, id)

	// when
	_, quietErr := w.repos.Fanfic.UpdateChapterWithCount(ctx, edit)
	quiet, quietGetErr := w.repos.Fanfic.GetByID(ctx, id)
	w.backdate(t, id)
	edit.ShowAsUpdate = true
	_, shownErr := w.repos.Fanfic.UpdateChapterWithCount(ctx, edit)
	shown, shownGetErr := w.repos.Fanfic.GetByID(ctx, id)

	// then
	require.NoError(t, quietErr)
	require.NoError(t, quietGetErr)
	assert.Equal(t, backdated, quiet.UpdatedAt)
	assert.Greater(t, quiet.EditedAt, backdated)
	require.NoError(t, shownErr)
	require.NoError(t, shownGetErr)
	assert.Greater(t, shown.UpdatedAt, backdated)
	assert.Greater(t, shown.EditedAt, backdated)
}

func (w storyWorld) profileOrder(t *testing.T, ascending bool) []string {
	t.Helper()

	rows, _, _, err := w.repos.Fanfic.List(context.Background(), spec.FanficListFilter{
		Reader:           spec.Reader{ID: w.author},
		IncludeOwnDrafts: true,
		AuthorID:         &w.author,
		Ratings:          allRatings,
		Sort:             "profile",
		Ascending:        ascending,
		Limit:            20,
	})
	require.NoError(t, err)

	return titles(rows)
}

func TestFanficRepository_NewStoriesGoToTheTopOfTheWritersOrder(t *testing.T) {
	// given
	w := newStoryWorld(t)
	w.story(t, "First", nil)
	w.story(t, "Second", func(s *spec.NewFanfic) { s.Status = "draft" })
	w.story(t, "Third", nil)

	// when
	newest := w.profileOrder(t, false)
	oldest := w.profileOrder(t, true)

	// then
	assert.Equal(t, []string{"Third", "Second", "First"}, newest)
	assert.Equal(t, []string{"First", "Second", "Third"}, oldest)
}

func TestFanficRepository_MovingAStoryShiftsOnlyTheWritersStoriesInBetween(t *testing.T) {
	// given four stories, shown newest first as D C B A, and another writer's story
	w := newStoryWorld(t)
	ctx := context.Background()
	a := w.story(t, "A", nil)
	w.story(t, "B", nil)
	w.story(t, "C", nil)
	d := w.story(t, "D", nil)
	other := daotest.CreateUser(t, w.repos)
	daotest.CreateFanfic(t, w.repos, daotest.PublishedFanfic(other.ID, "Someone else's", spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}}))

	// when A goes up to second from the top, then D is sent past the bottom
	require.NoError(t, w.repos.Fanfic.ReorderProfile(ctx, spec.FanficProfileMove{ID: a, AuthorID: w.author, Place: 2}))
	afterA := w.profileOrder(t, false)
	require.NoError(t, w.repos.Fanfic.ReorderProfile(ctx, spec.FanficProfileMove{ID: d, AuthorID: w.author, Place: 9}))
	afterD := w.profileOrder(t, false)
	var otherPosition int
	require.NoError(t, w.repos.DB().QueryRowContext(ctx, `SELECT profile_position FROM fanfics WHERE user_id = $1`, other.ID).Scan(&otherPosition))

	// then
	assert.Equal(t, []string{"D", "A", "C", "B"}, afterA)
	assert.Equal(t, []string{"A", "C", "B", "D"}, afterD)
	assert.Equal(t, 1, otherPosition)
}

func TestFanficRepository_PostingADraftOrALinkOnlyStoryPutsItOnTopOfTheWritersOrder(t *testing.T) {
	// given a draft and a link-only story started before two posted ones
	w := newStoryWorld(t)
	ctx := context.Background()
	draft := w.story(t, "Draft", func(s *spec.NewFanfic) { s.Status = "draft" })
	shared := w.story(t, "Shared", func(s *spec.NewFanfic) { s.Visibility = "unlisted" })
	w.story(t, "Older", nil)
	w.story(t, "Newer", nil)
	posting := func(id uuid.UUID, title string) spec.FanficUpdate {
		return spec.FanficUpdate{
			ID:         id,
			UserID:     w.author,
			Title:      title,
			Rating:     "general",
			Language:   "en",
			Status:     "in_progress",
			Visibility: "public",
		}
	}

	// when the draft is posted, then the link-only story is opened to everyone, then the draft is saved again
	_, _, postErr := w.repos.Fanfic.UpdateWithDetails(ctx, posting(draft, "Draft"))
	afterDraft := w.profileOrder(t, false)
	_, _, openErr := w.repos.Fanfic.UpdateWithDetails(ctx, posting(shared, "Shared"))
	afterShared := w.profileOrder(t, false)
	_, _, againErr := w.repos.Fanfic.UpdateWithDetails(ctx, posting(draft, "Draft"))
	afterAgain := w.profileOrder(t, false)

	// then
	require.NoError(t, postErr)
	assert.Equal(t, []string{"Draft", "Newer", "Older", "Shared"}, afterDraft)
	require.NoError(t, openErr)
	assert.Equal(t, []string{"Shared", "Draft", "Newer", "Older"}, afterShared)
	require.NoError(t, againErr)
	assert.Equal(t, afterShared, afterAgain)
}

func TestFanficRepository_MovingADeletedStoryIsNotFound(t *testing.T) {
	// given one writer whose only story was deleted, and one with a story left after another was deleted
	w := newStoryWorld(t)
	ctx := context.Background()
	only := w.story(t, "Only", nil)
	_, err := w.repos.Fanfic.DeleteFanfic(ctx, spec.FanficDelete{ID: only, UserID: w.author})
	require.NoError(t, err)
	other := daotest.CreateUser(t, w.repos)
	gone := daotest.CreateFanfic(t, w.repos, daotest.PublishedFanfic(other.ID, "Gone", spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}}))
	daotest.CreateFanfic(t, w.repos, daotest.PublishedFanfic(other.ID, "Kept", spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}}))
	_, err = w.repos.Fanfic.DeleteFanfic(ctx, spec.FanficDelete{ID: gone, UserID: other.ID})
	require.NoError(t, err)

	// when
	noneLeftErr := w.repos.Fanfic.ReorderProfile(ctx, spec.FanficProfileMove{ID: only, AuthorID: w.author, Place: 1})
	othersLeftErr := w.repos.Fanfic.ReorderProfile(ctx, spec.FanficProfileMove{ID: gone, AuthorID: other.ID, Place: 1})

	// then
	require.ErrorIs(t, noneLeftErr, daoerr.ErrNotFound)
	require.ErrorIs(t, othersLeftErr, daoerr.ErrNotFound)
}

func TestFanficRepository_MovingByPlaceSkipsTheGapADeletedStoryLeaves(t *testing.T) {
	// given four stories, shown newest first as Fourth Third Second First, with Third deleted
	w := newStoryWorld(t)
	ctx := context.Background()
	first := w.story(t, "First", nil)
	w.story(t, "Second", nil)
	third := w.story(t, "Third", nil)
	fourth := w.story(t, "Fourth", nil)
	_, err := w.repos.Fanfic.DeleteFanfic(ctx, spec.FanficDelete{ID: third, UserID: w.author})
	require.NoError(t, err)

	// when First goes to the second place, then Fourth to the last
	require.NoError(t, w.repos.Fanfic.ReorderProfile(ctx, spec.FanficProfileMove{ID: first, AuthorID: w.author, Place: 2}))
	afterFirst := w.profileOrder(t, false)
	require.NoError(t, w.repos.Fanfic.ReorderProfile(ctx, spec.FanficProfileMove{ID: fourth, AuthorID: w.author, Place: 3}))
	afterFourth := w.profileOrder(t, false)
	w.story(t, "Fifth", nil)

	// then places are counted over the stories that are left, and a new story still goes on top
	assert.Equal(t, []string{"Fourth", "First", "Second"}, afterFirst)
	assert.Equal(t, []string{"First", "Second", "Fourth"}, afterFourth)
	assert.Equal(t, []string{"Fifth", "First", "Second", "Fourth"}, w.profileOrder(t, false))
}

func TestFanficRepository_DeletingAChapterKeepsTheReturnedDate(t *testing.T) {
	// given a two-chapter story last returned and edited in 2020
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Trimmed", func(s *spec.NewFanfic) { s.FirstChapter = &spec.NewChapter{Title: "One", Body: "a", WordCount: 1} })
	second, err := w.repos.Fanfic.CreateChapterWithCount(ctx, spec.NewChapter{FanficID: id, AuthorID: w.author, Title: "Two", Body: "b", WordCount: 1})
	require.NoError(t, err)
	w.backdate(t, id)

	// when
	_, deleteErr := w.repos.Fanfic.DeleteChapterWithCount(ctx, second)
	got, getErr := w.repos.Fanfic.GetByID(ctx, id)

	// then
	require.NoError(t, deleteErr)
	require.NoError(t, getErr)
	assert.Equal(t, backdated, got.UpdatedAt)
	assert.Greater(t, got.EditedAt, backdated)
}

func TestFanficDAO_SuggestsTheTagsOtherStoriesUseMostUsedFirst(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	tagged := func(tags ...string) func(*spec.NewFanfic) {
		return func(s *spec.NewFanfic) { s.Relations.Tags = tags }
	}
	w.story(t, "Lamps", tagged("Slow burn", "Found family"))
	w.story(t, "Library", tagged("Slow burn", "Café au lait", "幼馴染"))
	w.story(t, "Unfinished", func(s *spec.NewFanfic) {
		s.Status = "draft"
		s.Relations.Tags = []string{"Slow dancing"}
	})
	w.story(t, "Tower", func(s *spec.NewFanfic) {
		s.Rating = "explicit"
		s.Relations.Tags = []string{"Slowly unravelling"}
	})
	w.story(t, "Biblioteca", func(s *spec.NewFanfic) {
		s.Language = "es"
		s.Relations.Tags = []string{"Slow burn"}
	})
	hider := spec.Reader{ID: daotest.CreateUser(t, w.repos).ID, HidesMature: true}
	englishOnly := spec.Reader{ID: daotest.CreateUser(t, w.repos).ID, Languages: []string{"en"}}

	// when
	typed, typedErr := w.repos.Fanfic.SuggestTags(ctx, spec.TagSuggestionQuery{Reader: aMember, Search: "slo", Limit: 20})
	hidden, hiddenErr := w.repos.Fanfic.SuggestTags(ctx, spec.TagSuggestionQuery{Reader: hider, Search: "slo", Limit: 20})
	english, englishErr := w.repos.Fanfic.SuggestTags(ctx, spec.TagSuggestionQuery{Reader: englishOnly, Search: "slow b", Limit: 20})
	unaccented, unaccentedErr := w.repos.Fanfic.SuggestTags(ctx, spec.TagSuggestionQuery{Reader: aMember, Search: "cafe", Limit: 20})
	unspaced, unspacedErr := w.repos.Fanfic.SuggestTags(ctx, spec.TagSuggestionQuery{Reader: aMember, Search: "馴染", Limit: 20})
	first, firstErr := w.repos.Fanfic.SuggestTags(ctx, spec.TagSuggestionQuery{Reader: aMember, Search: "slo", Limit: 1})

	// then
	require.NoError(t, typedErr)
	require.NoError(t, hiddenErr)
	require.NoError(t, englishErr)
	require.NoError(t, unaccentedErr)
	require.NoError(t, unspacedErr)
	require.NoError(t, firstErr)
	assert.Equal(t, []model.TagUse{{Tag: "Slow burn", StoryCount: 3}, {Tag: "Slowly unravelling", StoryCount: 1}}, typed)
	assert.Equal(t, []model.TagUse{{Tag: "Slow burn", StoryCount: 3}, {Tag: "Slowly unravelling", HiddenCount: 1}}, hidden)
	assert.Equal(t, []model.TagUse{{Tag: "Slow burn", StoryCount: 2, HiddenCount: 1}}, english)
	assert.Equal(t, []model.TagUse{{Tag: "Café au lait", StoryCount: 1}}, unaccented)
	assert.Equal(t, []model.TagUse{{Tag: "幼馴染", StoryCount: 1}}, unspaced)
	assert.Equal(t, []model.TagUse{{Tag: "Slow burn", StoryCount: 3}}, first)
}

func (w storyWorld) tagCounts(t *testing.T, tag string) storyCounts {
	t.Helper()

	var got storyCounts
	err := w.repos.DB().QueryRowContext(context.Background(), `
		SELECT COALESCE(SUM(l.story_count + l.mature_story_count + l.not_rated_story_count), 0),
		       COALESCE(SUM(l.story_count + l.not_rated_story_count), 0)
		FROM tags tg
		JOIN tag_language_counts l ON l.tag_id = tg.id
		WHERE tg.name = $1`, tag).Scan(&got.everyone, &got.public)
	require.NoError(t, err)

	return got
}

func (w storyWorld) tagExists(t *testing.T, tag string) bool {
	t.Helper()

	var exists bool
	require.NoError(t, w.repos.DB().QueryRowContext(context.Background(), `SELECT EXISTS (SELECT 1 FROM tags WHERE name = $1)`, tag).Scan(&exists))

	return exists
}

func (w storyWorld) tagCountsAgreeWithARecount(t *testing.T) {
	t.Helper()

	var wrongCounts, unused int
	err := w.repos.DB().QueryRowContext(context.Background(), `
		WITH recount AS (
		    SELECT ft.tag_id, f.language, SUM(t.story_count) AS stories, SUM(t.public_story_count) AS public_stories,
		           SUM(t.mature_story_count) AS mature, SUM(t.mature_public_story_count) AS mature_public,
		           SUM(t.not_rated_story_count) AS not_rated, SUM(t.not_rated_public_story_count) AS not_rated_public
		    FROM fanfic_tags ft
		    JOIN fanfics f ON f.id = ft.fanfic_id
		    CROSS JOIN LATERAL story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
		    GROUP BY ft.tag_id, f.language
		)
		SELECT
		    (SELECT COUNT(*) FROM recount r FULL JOIN tag_language_counts l ON l.tag_id = r.tag_id AND l.language = r.language
		     WHERE COALESCE(r.stories, 0) <> COALESCE(l.story_count, 0)
		        OR COALESCE(r.public_stories, 0) <> COALESCE(l.public_story_count, 0)
		        OR COALESCE(r.mature, 0) <> COALESCE(l.mature_story_count, 0)
		        OR COALESCE(r.mature_public, 0) <> COALESCE(l.mature_public_story_count, 0)
		        OR COALESCE(r.not_rated, 0) <> COALESCE(l.not_rated_story_count, 0)
		        OR COALESCE(r.not_rated_public, 0) <> COALESCE(l.not_rated_public_story_count, 0)),
		    (SELECT COUNT(*) FROM tags t WHERE NOT EXISTS (SELECT 1 FROM fanfic_tags ft WHERE ft.tag_id = t.id))`).Scan(&wrongCounts, &unused)
	require.NoError(t, err)
	assert.Zero(t, wrongCounts, "stored tag counts differ from a recount")
	assert.Zero(t, unused, "tags no story uses are still stored")
}

func TestFanficTagCounts_FollowEveryChangeToAStory(t *testing.T) {
	tagged := func(s *spec.NewFanfic) { s.Relations.Tags = []string{"Lamps"} }
	draft := func(s *spec.NewFanfic) {
		tagged(s)
		s.Status = "draft"
	}
	mature := func(s *spec.NewFanfic) {
		tagged(s)
		s.Rating = "mature"
	}

	tests := []struct {
		name string
		edit func(*spec.NewFanfic)
		when func(t *testing.T, w storyWorld, story uuid.UUID)
		want storyCounts
	}{
		{name: "a posted story counts its tags for everyone", edit: tagged, want: storyCounts{1, 1}},
		{name: "a draft's tags count for nobody", edit: draft},
		{name: "a Mature story's tags are left out for readers who hide Mature", edit: mature, want: storyCounts{1, 0}},
		{
			name: "posting a draft counts its tags",
			edit: draft,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET status = 'complete', published_at = NOW() WHERE id = $1`, story)
			},
			want: storyCounts{1, 1},
		},
		{
			name: "rating a story Explicit leaves its tags out for readers who hide Mature",
			edit: tagged,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET rating = 'explicit' WHERE id = $1`, story)
			},
			want: storyCounts{1, 0},
		},
		{
			name: "going back to a draft stops counting its tags",
			edit: tagged,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `UPDATE fanfics SET status = 'draft' WHERE id = $1`, story)
			},
		},
		{
			name: "taking the tag off stops counting it",
			edit: tagged,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfic_tags WHERE fanfic_id = $1`, story)
			},
		},
		{
			name: "pointing the story at another tag moves its count",
			edit: tagged,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `INSERT INTO tags (name) VALUES ('Lanterns')`)
				w.exec(t, `UPDATE fanfic_tags SET tag_id = (SELECT id FROM tags WHERE name = 'Lanterns') WHERE fanfic_id = $1`, story)
			},
		},
		{
			name: "deleting the story stops counting its tags",
			edit: tagged,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				w.exec(t, `DELETE FROM fanfics WHERE id = $1`, story)
			},
		},
		{
			name: "deleting the writer stops counting their tags",
			edit: tagged,
			when: func(t *testing.T, w storyWorld, _ uuid.UUID) {
				w.exec(t, `DELETE FROM users WHERE id = $1`, w.author)
			},
		},
		{
			name: "saving the story's tags again keeps the count",
			edit: tagged,
			when: func(t *testing.T, w storyWorld, story uuid.UUID) {
				require.NoError(t, w.repos.Fanfic.ReplaceRelations(context.Background(), story, spec.FanficRelations{
					CategoryIDs: []uuid.UUID{w.category},
					Tags:        []string{"lamps"},
				}))
			},
			want: storyCounts{1, 1},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			w := newStoryWorld(t)
			story := w.story(t, "The Grey Wolf", tc.edit)
			w.story(t, "Untagged", nil)

			// when
			if tc.when != nil {
				tc.when(t, w, story)
			}

			// then
			assert.Equal(t, tc.want, w.tagCounts(t, "Lamps"))
			w.tagCountsAgreeWithARecount(t)
		})
	}
}

func TestTags_AreSharedAndKeepTheSpellingTheyWereFirstUsedWith(t *testing.T) {
	// given a story tagged "Slow burn"
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "First", func(s *spec.NewFanfic) { s.Relations.Tags = []string{"Slow burn"} })

	// when another story is tagged "slow burn"
	second := w.story(t, "Second", func(s *spec.NewFanfic) { s.Relations.Tags = []string{"slow burn"} })

	// then both use the one tag, shown as it was first typed
	story, err := w.repos.Fanfic.GetByID(ctx, second)
	require.NoError(t, err)
	assert.Equal(t, []string{"Slow burn"}, story.Relations.Tags)
	assert.Equal(t, storyCounts{2, 2}, w.tagCounts(t, "Slow burn"))
	w.tagCountsAgreeWithARecount(t)
}

func TestTags_TakingTheLastUseOffATagDeletesIt(t *testing.T) {
	// given two stories sharing one tag, and one of them with a tag of its own
	w := newStoryWorld(t)
	ctx := context.Background()
	kept := w.story(t, "Kept", func(s *spec.NewFanfic) { s.Relations.Tags = []string{"Lamps", "Lanterns"} })
	w.story(t, "Other", func(s *spec.NewFanfic) { s.Relations.Tags = []string{"Lamps"} })

	// when the first story drops both tags
	require.NoError(t, w.repos.Fanfic.ReplaceRelations(ctx, kept, spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}}))

	// then the tag only it used is gone, and the shared one stays
	assert.False(t, w.tagExists(t, "Lanterns"))
	assert.Equal(t, storyCounts{1, 1}, w.tagCounts(t, "Lamps"))
	w.tagCountsAgreeWithARecount(t)
}

func TestTags_AVersionOneBackupRestoresItsTagsOntoTheSharedTags(t *testing.T) {
	// given a story already tagged "Slow burn", and a version 1 backup listing its tags as words
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Existing", func(s *spec.NewFanfic) { s.Relations.Tags = []string{"Slow burn"} })
	var manifest dto.BackupManifest
	require.NoError(t, json.Unmarshal([]byte(`{"format":"fanfiction.moe backup","version":1,"stories":[
		{"title":"Restored","rating":"general","status":"complete","tags":["slow burn","Found family"],"chapters":[{"body":"<p>a</p>"}]}]}`), &manifest))

	// when the backed-up story is created from it
	restored := w.story(t, manifest.Stories[0].Title, func(s *spec.NewFanfic) { s.Relations.Tags = manifest.Stories[0].Tags })

	// then its tags come back, the shared one in its existing spelling
	story, err := w.repos.Fanfic.GetByID(ctx, restored)
	require.NoError(t, err)
	assert.Equal(t, 1, manifest.Version)
	assert.Equal(t, []string{"Slow burn", "Found family"}, story.Relations.Tags)
	w.tagCountsAgreeWithARecount(t)
}

func TestFanficDAO_AWaitingCharacterJoinsTheStorysPairingsWhenAdded(t *testing.T) {
	// given a story pairing Victorique with Kazuya, waiting on Avril to join them
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Waiting", paired(w.victorique, w.kazuya))

	// when
	added, err := w.repos.Fanfic.AppendCharacter(ctx, spec.FanficCharacterAdd{FanficID: id, CharacterID: w.avril, Pairings: []int{0, 7}})

	// then she joins the pairing that exists and the missing one is ignored
	require.NoError(t, err)
	assert.True(t, added)
	got, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, []model.FanficPairing{{Kind: model.PairingRomantic, CharacterIDs: []uuid.UUID{w.victorique, w.kazuya, w.avril}}}, got.Relations.Pairings)
}

func TestTags_KeepTheOrderTheWriterAddedThem(t *testing.T) {
	// given a story tagged out of alphabetical order
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Ordered", func(s *spec.NewFanfic) { s.Relations.Tags = []string{"Zebra", "apple", "Mango"} })

	// when the writer drops one, moves one and adds another at the end
	require.NoError(t, w.repos.Fanfic.ReplaceRelations(ctx, id, spec.FanficRelations{
		CategoryIDs: []uuid.UUID{w.category},
		Tags:        []string{"Mango", "Zebra", "Kiwi"},
	}))

	// then the story page and the story cards both show them in the writer's order
	story, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)
	batch, err := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{id})
	require.NoError(t, err)
	assert.Equal(t, []string{"Mango", "Zebra", "Kiwi"}, story.Relations.Tags)
	assert.Equal(t, []string{"Mango", "Zebra", "Kiwi"}, batch.For(id).Tags)
	w.tagCountsAgreeWithARecount(t)
}

func TestFanficDAO_KeepsTheCoverCaptionTheWriterGave(t *testing.T) {
	// given a story whose cover caption credits the artist
	w := newStoryWorld(t)
	ctx := context.Background()
	id := w.story(t, "Lamps", func(s *spec.NewFanfic) { s.CoverCaption = "Art by Avril, https://example.com/avril" })
	created, err := w.repos.Fanfic.GetByID(ctx, id)
	require.NoError(t, err)

	// when the writer changes it
	_, updateErr := w.repos.Fanfic.Update(ctx, spec.FanficUpdate{
		ID:           id,
		UserID:       w.author,
		Title:        created.Title,
		Rating:       created.Rating,
		Language:     created.Language,
		Status:       created.Status,
		Visibility:   created.Visibility,
		CoverCaption: "Commissioned from Grevil",
	})
	got, getErr := w.repos.Fanfic.GetByID(ctx, id)

	// then
	require.NoError(t, updateErr)
	require.NoError(t, getErr)
	assert.Equal(t, "Art by Avril, https://example.com/avril", created.CoverCaption)
	assert.Equal(t, "Commissioned from Grevil", got.CoverCaption)
}
