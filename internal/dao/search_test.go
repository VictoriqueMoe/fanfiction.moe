package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func searchTitles(results []model.SearchResult) []string {
	out := make([]string, 0, len(results))
	for _, result := range results {
		out = append(out, result.Title)
	}

	return out
}

func searchFor(t *testing.T, w storyWorld, query string, scope spec.SearchScope, types ...model.SearchEntityType) []string {
	t.Helper()

	results, err := w.repos.Search.Search(context.Background(), spec.SearchQuery{
		SearchScope: scope,
		Query:       query,
		Types:       types,
		Limit:       20,
	})
	require.NoError(t, err)

	return searchTitles(results)
}

func TestSearchDAO_MarksAFandomOnlyWhenItsNameOrAliasWasTypedInFull(t *testing.T) {
	// given a fandom known by a second name
	w := newStoryWorld(t)
	ctx := context.Background()
	fandom := daotest.CreateCategory(t, w.repos, w.author, "Umineko: When They Cry")
	require.NoError(t, w.repos.Category.AddAlias(ctx, fandom, "Umineko no Naku Koro ni"))
	search := func(query string) model.SearchResult {
		results, err := w.repos.Search.Search(ctx, spec.SearchQuery{Query: query, Types: []model.SearchEntityType{model.SearchEntityFandom}, Limit: 20})
		require.NoError(t, err)
		require.Len(t, results, 1)

		return results[0]
	}

	// when
	byAlias := search("umineko no naku koro ni")
	byName := search("Umineko: When They Cry")
	byWord := search("umineko")

	// then
	assert.True(t, byAlias.Exact)
	assert.True(t, byName.Exact)
	assert.False(t, byWord.Exact)
}

func TestSearchDAO_FindsStoriesByWordsInTheirOwnLanguage(t *testing.T) {
	// given a Spanish summary the Spanish stemmer understands, and a Japanese title no stemmer splits
	w := newStoryWorld(t)
	w.story(t, "Las bibliotecas", func(s *spec.NewFanfic) {
		s.Language = "es"
		s.Summary = "Ella vive entre bibliotecas antiguas."
	})
	w.story(t, "図書館の少女", func(s *spec.NewFanfic) { s.Language = "ja" })
	w.story(t, "Unrelated", nil)
	reader := spec.SearchScope{SignedIn: true, Adult: true}
	spanishReader := spec.SearchScope{Language: "es", SignedIn: true, Adult: true}

	// when
	spanish := searchFor(t, w, "biblioteca", spanishReader, model.SearchEntityFanfic)
	japanese := searchFor(t, w, "図書館", reader, model.SearchEntityFanfic)

	// then
	assert.Equal(t, []string{"Las bibliotecas"}, spanish)
	assert.Equal(t, []string{"図書館の少女"}, japanese)
}

func TestSearchDAO_FindsWordsWhateverTheirAccents(t *testing.T) {
	// given titles and a name written with accents, searched for without them
	w := newStoryWorld(t)
	daotest.CreateCharacter(t, w.repos, w.category, w.author, "Louise Françoise Le Blanc de La Vallière")
	stories := []struct {
		language string
		title    string
	}{
		{language: "fr", title: "Les élèves de la magie"},
		{language: "de", title: "Das Mädchen und der Drache"},
		{language: "vi", title: "Tiếng Việt và tình yêu"},
		{language: "ru", title: "Новогодняя ёлка"},
		{language: "el", title: "Η αγάπη μου"},
		{language: "pl", title: "Żółw i zając"},
		{language: "es", title: "Pokémon y yo"},
		{language: "tr", title: "Gökyüzü ve Işık"},
	}
	for _, story := range stories {
		w.story(t, story.title, func(s *spec.NewFanfic) { s.Language = story.language })
	}
	reader := spec.SearchScope{SignedIn: true, Adult: true}
	frenchReader := spec.SearchScope{Language: "fr", SignedIn: true, Adult: true}

	tests := []struct {
		name  string
		query string
		scope spec.SearchScope
		kind  model.SearchEntityType
		wants []string
	}{
		{name: "a French name", query: "valliere", scope: reader, kind: model.SearchEntityCharacter, wants: []string{"Louise Françoise Le Blanc de La Vallière"}},
		{name: "a French name with its first word", query: "louise francoise", scope: reader, kind: model.SearchEntityCharacter, wants: []string{"Louise Françoise Le Blanc de La Vallière"}},
		{name: "a French word in another form", query: "eleve", scope: frenchReader, kind: model.SearchEntityFanfic, wants: []string{"Les élèves de la magie"}},
		{name: "a German umlaut", query: "madchen", scope: reader, kind: model.SearchEntityFanfic, wants: []string{"Das Mädchen und der Drache"}},
		{name: "Vietnamese tones", query: "tieng viet", scope: reader, kind: model.SearchEntityFanfic, wants: []string{"Tiếng Việt và tình yêu"}},
		{name: "a Russian ё", query: "елка", scope: reader, kind: model.SearchEntityFanfic, wants: []string{"Новогодняя ёлка"}},
		{name: "Greek stress marks", query: "αγαπη", scope: reader, kind: model.SearchEntityFanfic, wants: []string{"Η αγάπη μου"}},
		{name: "Polish letters", query: "zolw", scope: reader, kind: model.SearchEntityFanfic, wants: []string{"Żółw i zając"}},
		{name: "a Spanish accent", query: "pokemon", scope: reader, kind: model.SearchEntityFanfic, wants: []string{"Pokémon y yo"}},
		{name: "Turkish letters", query: "gokyuzu", scope: reader, kind: model.SearchEntityFanfic, wants: []string{"Gökyüzü ve Işık"}},
		{name: "the accented spelling still works", query: "Vallière", scope: reader, kind: model.SearchEntityCharacter, wants: []string{"Louise Françoise Le Blanc de La Vallière"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := searchFor(t, w, tt.query, tt.scope, tt.kind)

			// then
			assert.ElementsMatch(t, tt.wants, got)
		})
	}
}

func TestSearchDAO_FindsWordsInEveryScript(t *testing.T) {
	// given titles in scripts with and without spaces between words
	w := newStoryWorld(t)
	stories := []struct {
		language string
		title    string
	}{
		{language: "hi", title: "मेरी प्रेम कहानी"},
		{language: "ar", title: "قصة الحب الأول"},
		{language: "he", title: "סיפור אהבה ראשון"},
		{language: "fa", title: "داستان عشق من"},
		{language: "uk", title: "Історія кохання"},
		{language: "bn", title: "আমার ভালোবাসার গল্প"},
		{language: "th", title: "สมชายใจดีกับเพื่อนรัก"},
		{language: "ko", title: "마법소녀의 이야기"},
	}
	for _, story := range stories {
		w.story(t, story.title, func(s *spec.NewFanfic) { s.Language = story.language })
	}
	reader := spec.SearchScope{SignedIn: true, Adult: true}

	tests := []struct {
		name  string
		query string
		wants []string
	}{
		{name: "a Hindi word", query: "प्रेम", wants: []string{"मेरी प्रेम कहानी"}},
		{name: "an Arabic word", query: "الحب", wants: []string{"قصة الحب الأول"}},
		{name: "a Hebrew word", query: "אהבה", wants: []string{"סיפור אהבה ראשון"}},
		{name: "a Persian word", query: "عشق", wants: []string{"داستان عشق من"}},
		{name: "a Ukrainian word", query: "кохання", wants: []string{"Історія кохання"}},
		{name: "the start of a Bengali word", query: "ভালোবাসা", wants: []string{"আমার ভালোবাসার গল্প"}},
		{name: "a Thai word inside unbroken text", query: "เพื่อนรัก", wants: []string{"สมชายใจดีกับเพื่อนรัก"}},
		{name: "a Korean word with its particle attached", query: "마법", wants: []string{"마법소녀의 이야기"}},
		{name: "a Korean word inside a compound", query: "소녀", wants: []string{"마법소녀의 이야기"}},
		{name: "a short Thai word inside unbroken text", query: "ใจดี", wants: []string{"สมชายใจดีกับเพื่อนรัก"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := searchFor(t, w, tt.query, reader, model.SearchEntityFanfic)

			// then
			assert.ElementsMatch(t, tt.wants, got)
		})
	}
}

func TestSearchDAO_FindsWordsInsideChineseAndJapaneseText(t *testing.T) {
	// given titles, a summary and a name written without spaces between words
	w := newStoryWorld(t)
	daotest.CreateCharacter(t, w.repos, w.category, w.author, "ルイズ・フランソワーズ・ル・ブラン・ド・ラ・ヴァリエール")
	w.story(t, "図書館の少女", func(s *spec.NewFanfic) { s.Language = "ja" })
	w.story(t, "我的魔法少女", func(s *spec.NewFanfic) { s.Language = "zh" })
	w.story(t, "少年の冒険", func(s *spec.NewFanfic) { s.Language = "ja" })
	w.story(t, "我愛你", func(s *spec.NewFanfic) { s.Language = "zh" })
	w.story(t, "夜の物語", func(s *spec.NewFanfic) {
		s.Language = "ja"
		s.Summary = "僕は魔法使いの弟子になった。"
	})
	reader := spec.SearchScope{SignedIn: true, Adult: true}

	tests := []struct {
		name  string
		query string
		kind  model.SearchEntityType
		wants []string
	}{
		{name: "a Japanese word at the end of a title", query: "少女", kind: model.SearchEntityFanfic, wants: []string{"図書館の少女", "我的魔法少女"}},
		{name: "a Chinese word in the middle of a title", query: "魔法", kind: model.SearchEntityFanfic, wants: []string{"我的魔法少女", "夜の物語"}},
		{name: "a Japanese word inside a summary", query: "魔法使い", kind: model.SearchEntityFanfic, wants: []string{"夜の物語"}},
		{name: "a single Chinese character", query: "愛", kind: model.SearchEntityFanfic, wants: []string{"我愛你"}},
		{name: "a word sharing one character finds nothing else", query: "少年", kind: model.SearchEntityFanfic, wants: []string{"少年の冒険"}},
		{name: "a Japanese name by its last part", query: "ヴァリエール", kind: model.SearchEntityCharacter, wants: []string{"ルイズ・フランソワーズ・ル・ブラン・ド・ラ・ヴァリエール"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := searchFor(t, w, tt.query, reader, tt.kind)

			// then
			assert.ElementsMatch(t, tt.wants, got)
		})
	}
}

func TestSearchDAO_FindsAnnouncementsByTheirWordsInEveryScript(t *testing.T) {
	// given announcements written in scripts with and without spaces between words
	w := newStoryWorld(t)
	ctx := context.Background()
	announcements := []struct {
		title string
		body  string
	}{
		{title: "Café reopens", body: "The reading room is **open** again. <strong>Hooray</strong>"},
		{title: "Новый раздел", body: "Для историй."},
		{title: "إعلان جديد", body: "مرحبا"},
		{title: "新しい図書館", body: "本を読もう"},
		{title: "ห้องสมุดใหม่", body: "ยินดีต้อนรับ"},
		{title: "새로운 소식", body: "안녕하세요"},
	}
	for _, announcement := range announcements {
		_, err := w.repos.Announcement.Create(ctx, spec.NewAnnouncement{AuthorID: w.author, Title: announcement.title, Body: announcement.body})
		require.NoError(t, err)
	}
	visitor := spec.SearchScope{}

	tests := []struct {
		name  string
		query string
		wants []string
	}{
		{name: "a word without its accent", query: "cafe", wants: []string{"Café reopens"}},
		{name: "words from the body", query: "reading room", wants: []string{"Café reopens"}},
		{name: "a word set in bold", query: "open", wants: []string{"Café reopens"}},
		{name: "a raw HTML tag in the body matches nothing", query: "strong", wants: []string{}},
		{name: "a Russian word", query: "раздел", wants: []string{"Новый раздел"}},
		{name: "an Arabic word", query: "إعلان", wants: []string{"إعلان جديد"}},
		{name: "a Japanese word inside unbroken text", query: "図書館", wants: []string{"新しい図書館"}},
		{name: "a Thai word inside unbroken text", query: "สมุด", wants: []string{"ห้องสมุดใหม่"}},
		{name: "a Korean word", query: "소식", wants: []string{"새로운 소식"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := searchFor(t, w, tt.query, visitor, model.SearchEntityAnnouncement)

			// then
			assert.ElementsMatch(t, tt.wants, got)
		})
	}
}

func TestSearchDAO_FindsEachKindByNameAliasTagOrTypo(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	umineko := daotest.CreateCategory(t, w.repos, w.author, "Umineko no Naku Koro ni")
	daotest.CreateCharacter(t, w.repos, umineko, w.author, "Battler Ushiromiya")
	_, err := w.repos.DB().ExecContext(ctx, `INSERT INTO category_aliases (category_id, alias) VALUES ($1, 'ゴシック')`, w.category)
	require.NoError(t, err)
	w.story(t, "Rokkenjima", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{umineko}
		s.Relations.Tags = []string{"Slow burn"}
	})
	reader := spec.SearchScope{SignedIn: true, Adult: true}

	tests := []struct {
		name  string
		query string
		kind  model.SearchEntityType
		wants []string
	}{
		{name: "a fandom by its name", query: "gosick", kind: model.SearchEntityFandom, wants: []string{"GOSICK"}},
		{name: "a fandom by a typo", query: "gosik", kind: model.SearchEntityFandom, wants: []string{"GOSICK"}},
		{name: "a fandom by an alias in any script", query: "ゴシック", kind: model.SearchEntityFandom, wants: []string{"GOSICK"}},
		{name: "a fandom by one whole word of a long name", query: "naku", kind: model.SearchEntityFandom, wants: []string{"Umineko no Naku Koro ni"}},
		{name: "a character by first name", query: "battler", kind: model.SearchEntityCharacter, wants: []string{"Battler Ushiromiya"}},
		{name: "a story by its tag", query: "slow burn", kind: model.SearchEntityFanfic, wants: []string{"Rokkenjima"}},
		{name: "a character by the start of a name while typing", query: "victo", kind: model.SearchEntityCharacter, wants: []string{"Victorique de Blois"}},
		{name: "a character by a whole word then the start of the next", query: "kazuya kuj", kind: model.SearchEntityCharacter, wants: []string{"Kazuya Kujou"}},
		{name: "a fandom by the start of a word inside its name", query: "umineko nak", kind: model.SearchEntityFandom, wants: []string{"Umineko no Naku Koro ni"}},
		{name: "a story by the start of its title", query: "rokken", kind: model.SearchEntityFanfic, wants: []string{"Rokkenjima"}},
		{name: "punctuation alone matches nothing", query: "!!!", kind: model.SearchEntityFandom, wants: []string{}},
		{name: "a backslash matches nothing", query: `\`, kind: model.SearchEntityFandom, wants: []string{}}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := searchFor(t, w, tt.query, reader, tt.kind)

			// then
			assert.ElementsMatch(t, tt.wants, got)
		})
	}
}

func TestSearchDAO_KeepsCharactersInsideTheChosenFandoms(t *testing.T) {
	// given the same name in two fandoms
	w := newStoryWorld(t)
	other := daotest.CreateCategory(t, w.repos, w.author, "Doctor Who")
	daotest.CreateCharacter(t, w.repos, w.category, w.author, "The Doctor")
	daotest.CreateCharacter(t, w.repos, other, w.author, "The Doctor")

	// when
	results, err := w.repos.Search.Search(context.Background(), spec.SearchQuery{
		Parents: []string{other.String()},
		Query:   "doctor",
		Types:   []model.SearchEntityType{model.SearchEntityCharacter},
		Limit:   20,
	})

	// then
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NotNil(t, results[0].ParentID)
	assert.Equal(t, other.String(), *results[0].ParentID)
	assert.Equal(t, "Doctor Who", *results[0].ParentTitle)
}

func TestSearchDAO_GivesEachFandomItsMediaTypeAsParent(t *testing.T) {
	// given GOSICK is filed under anime
	w := newStoryWorld(t)

	// when
	inAnime, animeErr := w.repos.Search.Search(context.Background(), spec.SearchQuery{
		Parents: []string{"anime"},
		Query:   "gosick",
		Types:   []model.SearchEntityType{model.SearchEntityFandom},
		Limit:   20,
	})
	inBooks, booksErr := w.repos.Search.Search(context.Background(), spec.SearchQuery{
		Parents: []string{"books"},
		Query:   "gosick",
		Types:   []model.SearchEntityType{model.SearchEntityFandom},
		Limit:   20,
	})

	// then
	require.NoError(t, animeErr)
	require.NoError(t, booksErr)
	require.Len(t, inAnime, 1)
	assert.Equal(t, "Anime & Manga", *inAnime[0].ParentTitle)
	assert.Empty(t, inBooks)
}

func TestSearchDAO_RanksCharactersOnlyByStoriesTheReaderCouldOpen(t *testing.T) {
	// given two characters called Lamp: one in a published story, the other only in drafts and an unlisted story
	w := newStoryWorld(t)
	ctx := context.Background()
	published := daotest.CreateCharacter(t, w.repos, w.category, w.author, "Lamp")
	other := daotest.CreateCategory(t, w.repos, w.author, "Spice and Wolf")
	tucked := daotest.CreateCharacter(t, w.repos, other, w.author, "Lamp")
	w.story(t, "Out there", func(s *spec.NewFanfic) { s.Relations.Characters = single(published) })
	for _, edit := range []func(*spec.NewFanfic){
		func(s *spec.NewFanfic) { s.Status = "draft" },
		func(s *spec.NewFanfic) { s.Status = "draft" },
		func(s *spec.NewFanfic) { s.Visibility = "unlisted" },
	} {
		w.story(t, "Tucked away", func(s *spec.NewFanfic) {
			edit(s)
			s.Relations.CategoryIDs = []uuid.UUID{other}
			s.Relations.Characters = single(tucked)
		})
	}
	first := func(viewer uuid.UUID) string {
		results, err := w.repos.Search.Search(ctx, spec.SearchQuery{
			SearchScope: spec.SearchScope{ViewerID: viewer, SignedIn: true},
			Query:       "Lamp",
			Types:       []model.SearchEntityType{model.SearchEntityCharacter},
			Limit:       20,
		})
		require.NoError(t, err)
		require.Len(t, results, 2)

		return results[0].ID
	}

	// when
	forReader := first(daotest.CreateUser(t, w.repos).ID)
	forWriter := first(w.author)

	// then
	assert.Equal(t, published.String(), forReader)
	assert.Equal(t, tucked.String(), forWriter, "the writer's own drafts and unlisted stories still count for them")
}

func TestSearchDAO_NeverFindsAnUnlistedStoryAndNamesNoWriterForAnAnonymousOne(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos)
	w.story(t, "Lantern link only", func(s *spec.NewFanfic) { s.Visibility = "unlisted" })
	w.story(t, "Lantern unsigned", func(s *spec.NewFanfic) { s.Anonymous = true })
	find := func(viewer uuid.UUID) []model.SearchResult {
		results, err := w.repos.Search.Search(ctx, spec.SearchQuery{
			SearchScope: spec.SearchScope{ViewerID: viewer, SignedIn: true},
			Query:       "lantern",
			Types:       []model.SearchEntityType{model.SearchEntityFanfic},
			Limit:       20,
		})
		require.NoError(t, err)

		return results
	}

	// when
	asReader := find(reader.ID)
	asWriter := find(w.author)

	// then
	require.Len(t, asReader, 1)
	assert.Equal(t, "Lantern unsigned", asReader[0].Title)
	assert.Empty(t, asReader[0].AuthorUsername)
	assert.Empty(t, asReader[0].AuthorDisplayName)
	require.Len(t, asWriter, 1, "the writer finds their unlisted story by its link, not by searching")
	assert.NotEmpty(t, asWriter[0].AuthorUsername)
}

func TestSearchDAO_HidesStoriesTheReaderMayNotSee(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Lantern public", nil)
	w.story(t, "Lantern draft", func(s *spec.NewFanfic) { s.Status = "draft" })
	w.story(t, "Lantern members", func(s *spec.NewFanfic) { s.Visibility = "registered" })
	w.story(t, "Lantern mature", func(s *spec.NewFanfic) { s.Rating = "mature" })

	banned := daotest.CreateUser(t, w.repos)
	bannedStory := daotest.PublishedFanfic(banned.ID, "Lantern banned", spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}})
	daotest.CreateFanfic(t, w.repos, bannedStory)
	_, err := w.repos.DB().ExecContext(ctx, `UPDATE users SET banned_at = NOW() WHERE id = $1`, banned.ID)
	require.NoError(t, err)

	tests := []struct {
		name  string
		scope spec.SearchScope
		wants []string
	}{
		{name: "a visitor", scope: spec.SearchScope{}, wants: []string{"Lantern public"}},
		{name: "a member", scope: spec.SearchScope{SignedIn: true}, wants: []string{"Lantern public", "Lantern members"}},
		{name: "a member who sees adult stories", scope: spec.SearchScope{SignedIn: true, Adult: true}, wants: []string{"Lantern public", "Lantern members", "Lantern mature"}},
		{name: "staff, banned authors included", scope: spec.SearchScope{SignedIn: true, Adult: true, IncludeHidden: true}, wants: []string{"Lantern public", "Lantern members", "Lantern mature", "Lantern banned"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := searchFor(t, w, "lantern", tt.scope, model.SearchEntityFanfic)

			// then no draft is ever found
			assert.ElementsMatch(t, tt.wants, got)
		})
	}
}

func TestSearchDAO_CountsEachMatchOnceWhenNameAndAliasBothMatch(t *testing.T) {
	// given
	w := newStoryWorld(t)
	_, err := w.repos.DB().ExecContext(context.Background(), `INSERT INTO category_aliases (category_id, alias) VALUES ($1, 'Gosick Red')`, w.category)
	require.NoError(t, err)

	lookup := spec.SearchQuery{
		Query: "gosick",
		Types: []model.SearchEntityType{model.SearchEntityFandom},
		Limit: 20,
	}

	// when
	results, err := w.repos.Search.Search(context.Background(), lookup)
	total, countErr := w.repos.Search.Count(context.Background(), lookup)

	// then
	require.NoError(t, err)
	require.NoError(t, countErr)
	assert.Equal(t, 1, total)
	assert.Equal(t, []string{"GOSICK"}, searchTitles(results))
}

func TestSearchDAO_QuickSearchLimitsEachSource(t *testing.T) {
	// given
	w := newStoryWorld(t)
	for _, name := range []string{"Lantern One", "Lantern Two", "Lantern Three"} {
		w.story(t, name, nil)
	}
	daotest.CreateCategory(t, w.repos, w.author, "Lantern Tales")

	// when
	results, err := w.repos.Search.QuickSearch(context.Background(), spec.QuickSearchQuery{
		SignedIn:     true,
		Query:        "lantern",
		Types:        []model.SearchEntityType{model.SearchEntityFanfic, model.SearchEntityFandom},
		PerTypeLimit: 2,
	})

	// then
	require.NoError(t, err)
	counts := map[model.SearchEntityType]int{}
	for _, result := range results {
		counts[result.EntityType]++
	}
	assert.Equal(t, 2, counts[model.SearchEntityFanfic])
	assert.Equal(t, 1, counts[model.SearchEntityFandom])
}

func TestSearchDAO_FindsMembersByUsernameOrDisplayName(t *testing.T) {
	// given
	w := newStoryWorld(t)
	member := daotest.CreateUser(t, w.repos)
	_, err := w.repos.DB().ExecContext(context.Background(), `UPDATE users SET display_name = 'Victorique Moe' WHERE id = $1`, member.ID)
	require.NoError(t, err)

	// when
	got := searchFor(t, w, "victorique", spec.SearchScope{}, model.SearchEntityUser)

	// then
	assert.Equal(t, []string{"Victorique Moe"}, got)
}

func TestSearchDAO_FindsMembersByTheirNameButNeverByTheirAboutText(t *testing.T) {
	// given one member named Victoria and another whose About text calls them a Victorian poet
	w := newStoryWorld(t)
	ctx := context.Background()
	named := daotest.CreateUser(t, w.repos)
	poet := daotest.CreateUser(t, w.repos)
	_, err := w.repos.DB().ExecContext(ctx, `UPDATE users SET display_name = 'Victoria' WHERE id = $1`, named.ID)
	require.NoError(t, err)
	_, err = w.repos.DB().ExecContext(ctx, `UPDATE users SET display_name = 'sangahnomiya', bio = '<p>a mournful Victorian poet</p>' WHERE id = $1`, poet.ID)
	require.NoError(t, err)

	// when
	got := searchFor(t, w, "victoria", spec.SearchScope{}, model.SearchEntityUser)

	// then
	assert.Equal(t, []string{"Victoria"}, got)
}

func TestSearchDAO_PutsTheBetterKnownOfTwoTitlesHoldingTheWholeNameFirst(t *testing.T) {
	// given a series and one of its novels, the novel's English title stored as its main title too
	w := newStoryWorld(t)
	ctx := context.Background()
	_, err := w.repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "books", Listings: []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q46751"}, Title: "Harry Potter and the Goblet of Fire", TitleEn: "Harry Potter and the Goblet of Fire", Popularity: 90},
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q8337"}, Title: "Harry Potter", Popularity: 171},
	}})
	require.NoError(t, err)
	_, err = w.repos.Listed.RankListings(ctx, "books")
	require.NoError(t, err)

	// when
	got := searchFor(t, w, "Harry Potter", spec.SearchScope{SignedIn: true, Adult: true}, model.SearchEntityTitle)

	// then
	assert.Equal(t, []string{"Harry Potter", "Harry Potter and the Goblet of Fire"}, got)
}

func TestSearchDAO_PutsATitleNamedExactlyWhatWasTypedFirst(t *testing.T) {
	// given the film named exactly M*A*S*H, and a far better known show whose name only holds the same letters
	w := newStoryWorld(t)
	ctx := context.Background()
	_, err := w.repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "films", Listings: []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindFilm, ExternalID: "Q494722"}, Title: "M*A*S*H", Popularity: 10},
	}})
	require.NoError(t, err)
	_, err = w.repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "tv", Listings: []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindTV, ExternalID: "1"}, Title: "Marvel's Hulk and the Agents of S.M.A.S.H.", Popularity: 9000},
	}})
	require.NoError(t, err)
	_, err = w.repos.Listed.RankListings(ctx, "films")
	require.NoError(t, err)
	_, err = w.repos.Listed.RankListings(ctx, "tv")
	require.NoError(t, err)

	// when
	everything := searchFor(t, w, "M*A*S*H", spec.SearchScope{SignedIn: true, Adult: true}, model.SearchEntityTitle)
	onlyTV := searchFor(t, w, "M*A*S*H", spec.SearchScope{SignedIn: true, Adult: true, Parents: []string{"tv"}}, model.SearchEntityTitle)

	// then
	require.NotEmpty(t, everything)
	assert.Equal(t, "M*A*S*H", everything[0])
	assert.NotContains(t, onlyTV, "M*A*S*H")
}

func TestCategoryDAO_ListVisibleStoryCountsCountsWhatTheReaderSees(t *testing.T) {
	// given a fandom with a general story and a mature one, read by someone who hides mature stories
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Everyone", nil)
	w.story(t, "Grown-ups", func(s *spec.NewFanfic) { s.Rating = "mature" })
	reader := daotest.CreateUser(t, w.repos)
	_, err := w.repos.DB().ExecContext(ctx, `UPDATE users SET hide_mature = TRUE WHERE id = $1`, reader.ID)
	require.NoError(t, err)

	// when
	hiding, hidingErr := w.repos.Category.ListVisibleStoryCounts(ctx, spec.VisibleStoriesLookup{CategoryIDs: []uuid.UUID{w.category}, ReaderID: reader.ID})
	showing, showingErr := w.repos.Category.ListVisibleStoryCounts(ctx, spec.VisibleStoriesLookup{CategoryIDs: []uuid.UUID{w.category}, ReaderID: w.author})

	// then
	require.NoError(t, hidingErr)
	require.NoError(t, showingErr)
	assert.Equal(t, model.VisibleStories{StoryCount: 1, HiddenCount: 1}, hiding[w.category])
	assert.Equal(t, model.VisibleStories{StoryCount: 2}, showing[w.category])
}

func TestSearchDAO_RanksAFandomAndAListedTitleOnTheSameScale(t *testing.T) {
	// given the world's GOSICK fandom, and a listed title that searches two name columns
	w := newStoryWorld(t)
	_, err := w.repos.Listed.UpsertListings(context.Background(), spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "28367"}, Title: "Gosick: Utsukushiki Kaibutsu wa Konton no Sen wo Shimiru", Popularity: 900},
	}})
	require.NoError(t, err)

	// when
	got := searchFor(t, w, "Gosick", spec.SearchScope{SignedIn: true, Adult: true}, model.SearchEntityFandom, model.SearchEntityTitle)

	// then the exact name comes first
	assert.Equal(t, []string{"GOSICK", "Gosick: Utsukushiki Kaibutsu wa Konton no Sen wo Shimiru"}, got)
}

func TestSearchDAO_PutsMatchesInATitleBeforeMatchesOnlyInTheText(t *testing.T) {
	// given a story named after the word, and a far more read story that only mentions it in its summary
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Lantern Night", nil)
	mentioned := w.story(t, "Quiet Harbour", func(s *spec.NewFanfic) { s.Summary = "A lantern glows over the harbour." })
	_, err := w.repos.DB().ExecContext(ctx, `UPDATE fanfics SET view_count = 500 WHERE id = $1`, mentioned)
	require.NoError(t, err)
	author := daotest.CreateUser(t, w.repos)
	_, err = w.repos.Announcement.Create(ctx, spec.NewAnnouncement{AuthorID: author.ID, Title: "Lantern festival", Body: "<p>News.</p>"})
	require.NoError(t, err)
	_, err = w.repos.Announcement.Create(ctx, spec.NewAnnouncement{AuthorID: author.ID, Title: "v1.2.0", Body: "<p>The lantern now lights the reader.</p>"})
	require.NoError(t, err)

	// when
	stories := searchFor(t, w, "lantern", spec.SearchScope{SignedIn: true, Adult: true}, model.SearchEntityFanfic)
	announcements := searchFor(t, w, "lantern", spec.SearchScope{}, model.SearchEntityAnnouncement)

	// then
	assert.Equal(t, []string{"Lantern Night", "Quiet Harbour"}, stories)
	assert.Equal(t, []string{"Lantern festival", "v1.2.0"}, announcements)
}

func TestSearchDAO_PutsTheMorePopularOfEquallyCloseMatchesFirst(t *testing.T) {
	// given two stories and two fandoms holding the same word, one of each more popular
	w := newStoryWorld(t)
	ctx := context.Background()
	w.story(t, "Lantern One", nil)
	read := w.story(t, "Lantern Two", nil)
	_, err := w.repos.DB().ExecContext(ctx, `UPDATE fanfics SET view_count = 50 WHERE id = $1`, read)
	require.NoError(t, err)
	written := daotest.CreateCategory(t, w.repos, w.author, "Lantern Tales")
	w.story(t, "Harbour", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{written} })
	daotest.CreateCategory(t, w.repos, w.author, "Lantern Lore")
	reader := spec.SearchScope{SignedIn: true, Adult: true}

	// when
	stories := searchFor(t, w, "lantern", reader, model.SearchEntityFanfic)
	fandoms := searchFor(t, w, "lantern", reader, model.SearchEntityFandom)

	// then the most read story and the fandom with stories come first
	assert.Equal(t, []string{"Lantern Two", "Lantern One"}, stories)
	assert.Equal(t, []string{"Lantern Tales", "Lantern Lore"}, fandoms)
}

func TestSearchDAO_PutsAMatchInTheShownNameBeforeOneOnlyInAnotherName(t *testing.T) {
	// given a fandom named after the word, and a fandom with stories that only holds it in another name
	w := newStoryWorld(t)
	ctx := context.Background()
	daotest.CreateCategory(t, w.repos, w.author, "Lantern Tales")
	known := daotest.CreateCategory(t, w.repos, w.author, "Harbour Days")
	require.NoError(t, w.repos.Category.AddAlias(ctx, known, "Tales of the Lantern"))
	w.story(t, "Harbour", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{known} })

	// when
	got := searchFor(t, w, "lantern", spec.SearchScope{SignedIn: true, Adult: true}, model.SearchEntityFandom)

	// then
	assert.Equal(t, []string{"Lantern Tales", "Harbour Days"}, got)
}

func TestSearchDAO_FindsAnOutsideTitleByItsOtherNamesInEveryScript(t *testing.T) {
	// given a listed title whose Japanese and Russian names are only among its other names
	w := newStoryWorld(t)
	ctx := context.Background()
	_, err := w.repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "486"}, Title: "Kino no Tabi", TitleEn: "Kino's Journey", Popularity: 600},
	}})
	require.NoError(t, err)
	_, err = w.repos.DB().ExecContext(ctx, `UPDATE external_titles SET synonyms = ARRAY['キノの旅', 'Путешествие Кино'] WHERE kind = 'anime' AND external_id = '486'`)
	require.NoError(t, err)
	reader := spec.SearchScope{SignedIn: true, Adult: true}

	// when
	japanese := searchFor(t, w, "キノの旅", reader, model.SearchEntityTitle)
	russian := searchFor(t, w, "путешествие", reader, model.SearchEntityTitle)

	// then
	assert.Equal(t, []string{"Kino's Journey"}, japanese)
	assert.Equal(t, []string{"Kino's Journey"}, russian)
}

func TestSearchDAO_PutsAWholeWordBeforeAMoreFamousNearMiss(t *testing.T) {
	// given a title holding the typed word, and a far better known one that only looks like it
	w := newStoryWorld(t)
	ctx := context.Background()
	_, err := w.repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "21843"}, Title: "Shingeki no Bahamut", Popularity: 10},
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "30001"}, Title: "Takeda Shingen", Popularity: 900},
	}})
	require.NoError(t, err)
	_, err = w.repos.Listed.RankListings(ctx, "anime")
	require.NoError(t, err)

	// when
	got := searchFor(t, w, "Shingeki", spec.SearchScope{SignedIn: true, Adult: true}, model.SearchEntityTitle)

	// then
	assert.Equal(t, []string{"Shingeki no Bahamut", "Takeda Shingen"}, got)
}

func TestSearchDAO_RanksOutsideTitlesByTheirPlaceInTheirOwnList(t *testing.T) {
	// given anime counted in millions and films counted in tens, each list with a top and a bottom title
	w := newStoryWorld(t)
	ctx := context.Background()
	_, err := w.repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "anime", Listings: []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "1"}, Title: "Lantern Anime Bottom", Popularity: 1000000},
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "2"}, Title: "Lantern Anime Top", Popularity: 2000000},
	}})
	require.NoError(t, err)
	_, err = w.repos.Listed.UpsertListings(ctx, spec.ExternalListings{MediaType: "films", Listings: []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindFilm, ExternalID: "Q1"}, Title: "Lantern Film Bottom", Popularity: 5},
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindFilm, ExternalID: "Q2"}, Title: "Lantern Film Top", Popularity: 100},
	}})
	require.NoError(t, err)
	for _, mediaType := range []string{"anime", "films"} {
		_, err = w.repos.Listed.RankListings(ctx, mediaType)
		require.NoError(t, err)
	}

	// when
	got := searchFor(t, w, "lantern", spec.SearchScope{SignedIn: true, Adult: true}, model.SearchEntityTitle)

	// then the top of each list comes before the bottom of either, whatever its raw count
	require.Len(t, got, 4)
	assert.ElementsMatch(t, []string{"Lantern Anime Top", "Lantern Film Top"}, got[:2])
	assert.ElementsMatch(t, []string{"Lantern Anime Bottom", "Lantern Film Bottom"}, got[2:])
}

func TestListSearch_FindsAnEntryInEveryScript(t *testing.T) {
	// given a reader who bookmarked and follows stories, and a writer with series of the same names
	w := newStoryWorld(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, w.repos).ID
	stories := map[string]uuid.UUID{}
	seriesIDs := map[string]uuid.UUID{}
	titles := []string{"The Lantern Harbour", "Café au Lait", "ひぐらしのなく頃に", "Другая история"}
	for _, title := range titles {
		story := w.story(t, title, nil)
		stories[title] = story
		require.NoError(t, w.repos.Bookmark.Upsert(ctx, spec.BookmarkUpsert{UserID: reader, FanficID: story}))
		require.NoError(t, w.repos.Subscription.Subscribe(ctx, spec.SubscriptionRef{UserID: reader, TargetKind: spec.SubscriptionFanfic, TargetID: story}))

		seriesID, err := w.repos.Series.Create(ctx, spec.NewSeries{UserID: w.author, Title: title})
		require.NoError(t, err)
		seriesIDs[title] = seriesID
	}

	tests := []struct {
		name   string
		search string
		want   string
	}{
		{name: "a whole word", search: "harbour", want: "The Lantern Harbour"},
		{name: "the start of the last word", search: "lantern harb", want: "The Lantern Harbour"},
		{name: "without its accent", search: "cafe", want: "Café au Lait"},
		{name: "Japanese, written without spaces", search: "ひぐらし", want: "ひぐらしのなく頃に"},
		{name: "Cyrillic", search: "истор", want: "Другая история"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			bookmarks, bookmarkTotal, _, bookmarkErr := w.repos.Bookmark.ListByUser(ctx, spec.BookmarkPage{UserID: reader, Reader: spec.Reader{ID: reader}, IncludePrivate: true, Search: tt.search, Limit: 10})
			series, seriesTotal, seriesErr := w.repos.Series.ListByUser(ctx, spec.SeriesListing{UserID: w.author, Reader: spec.Reader{ID: w.author}, Search: tt.search, Limit: 10})
			follows, followErr := w.repos.Subscription.ListOfKind(ctx, spec.SubscriptionPage{Reader: spec.Reader{ID: reader}, Kind: spec.SubscriptionFanfic, Search: tt.search, Limit: 10})

			// then
			require.NoError(t, bookmarkErr)
			require.NoError(t, seriesErr)
			require.NoError(t, followErr)
			assert.Equal(t, 1, bookmarkTotal)
			require.Len(t, bookmarks, 1)
			assert.Equal(t, stories[tt.want], bookmarks[0].FanficID)
			assert.Equal(t, 1, seriesTotal)
			require.Len(t, series, 1)
			assert.Equal(t, seriesIDs[tt.want], series[0].ID)
			require.Len(t, follows, 1)
			assert.Equal(t, stories[tt.want], follows[0].TargetID)
			assert.Equal(t, int32(1), follows[0].Total)
		})
	}
}

func TestSearchDAO_MatchesTheWordsOfAFormattedSummaryNotItsMarkup(t *testing.T) {
	// given a summary with bold, a quote and an escaped ampersand
	w := newStoryWorld(t)
	w.story(t, "Quiet Harbour", func(s *spec.NewFanfic) {
		s.Summary = "<blockquote><p>A <strong>lanterne</strong> glows</p></blockquote><p>Fish &amp; chips</p>"
	})
	scope := spec.SearchScope{SignedIn: true, Adult: true}

	// when
	byWord := searchFor(t, w, "lanterne", scope, model.SearchEntityFanfic)
	byTag := searchFor(t, w, "strong", scope, model.SearchEntityFanfic)
	byQuote := searchFor(t, w, "blockquote", scope, model.SearchEntityFanfic)
	byEscape := searchFor(t, w, "amp", scope, model.SearchEntityFanfic)

	// then
	assert.Equal(t, []string{"Quiet Harbour"}, byWord)
	assert.Empty(t, byTag)
	assert.Empty(t, byQuote)
	assert.Empty(t, byEscape)
}
