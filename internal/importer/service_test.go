package importer

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/character"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/universe"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	testMocks struct {
		engine     *engine.MockEngine
		categories *repository.MockCategoryRepository
		characters *repository.MockCharacterRepository
		universes  *universe.MockService
		characterS *character.MockService
		fanfics    *fanfic.MockService
		listed     *listed.MockService
		pending    *repository.MockPendingCharacterRepository
		users      *repository.MockUserRepository
		language   string
	}
)

func newTestService(t *testing.T, works ...engine.Work) (Service, *testMocks) {
	t.Helper()

	m := &testMocks{
		engine:     engine.NewMockEngine(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		universes:  universe.NewMockService(t),
		characterS: character.NewMockService(t),
		fanfics:    fanfic.NewMockService(t),
		listed:     listed.NewMockService(t),
		pending:    repository.NewMockPendingCharacterRepository(t),
		users:      repository.NewMockUserRepository(t),
	}
	m.users.EXPECT().GetByID(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, id uuid.UUID, _ ...*sql.Tx) (*model.User, error) {
		return &model.User{ID: id, DefaultLanguage: m.language}, nil
	}).Maybe()
	m.engine.EXPECT().Accepts(mock.Anything).Return(true)
	m.engine.EXPECT().Name().Return("test").Maybe()
	m.engine.EXPECT().Read(mock.Anything, mock.Anything).Return(works, nil)
	m.fanfics.EXPECT().GetLanguages(mock.Anything).Return([]dto.LanguageResponse{{Code: "en", Name: "English"}, {Code: "es", Name: "Spanish"}}, nil)
	m.fanfics.EXPECT().GetGenres(mock.Anything).Return(&dto.GenreListResponse{Genres: []string{"Mystery", "Romance"}}, nil)

	return NewService(NewManager(m.engine), m.categories, m.characters, m.pending, m.users, m.universes, m.characterS, m.fanfics, m.listed), m
}

func TestImport_AStoryWithNoLanguageTakesTheMembersDefaultLanguage(t *testing.T) {
	tests := []struct {
		name     string
		language string
		member   string
		want     string
	}{
		{name: "no language, member reads Spanish", member: "es", want: "es"},
		{name: "a language the site does not know, member reads Spanish", language: "Klingon", member: "es", want: "es"},
		{name: "no language and no default set", want: "en"},
		{name: "the file's own language wins", language: "English", member: "es", want: "en"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			author := uuid.New()
			work := engine.Work{Title: "The Grey Wolf", Language: tc.language, Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
			svc, m := newTestService(t, work)
			m.language = tc.member
			m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
				return req.Language == tc.want
			})).Return(uuid.New(), nil)

			// when
			got, err := svc.Import(context.Background(), author, dto.ImportRequest{NoFandom: true}, source())

			// then
			require.NoError(t, err)
			assert.Len(t, got.Stories, 1)
		})
	}
}

func expectHomes(m *testMocks, rows ...model.Category) {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	m.categories.EXPECT().ListByIDs(mock.Anything, ids).Return(rows, nil)
}

func source() engine.Source {
	data := []byte("<html></html>")

	return engine.Source{Filename: "story.html", Content: bytes.NewReader(data), Size: int64(len(data))}
}

func TestImport_FilesAnAO3StoryInTheFandomItNamesAsADraft(t *testing.T) {
	// given
	author := uuid.New()
	gosick, kazuya, avril, created := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	work := engine.Work{
		Title:      "The Grey Wolf",
		Rating:     "teen",
		Language:   "Spanish",
		Warnings:   []string{"none_apply", "not_a_warning"},
		Fandoms:    []engine.Fandom{{Name: "GOSICK (Anime)"}},
		Characters: []engine.Character{{Name: "Kazuya"}, {Name: "Avril"}},
		Pairings: []engine.Pairing{
			{Kind: model.PairingRomantic, Names: []string{"Kazuya", "Kazuya"}},
			{Kind: model.PairingRomantic, Names: []string{"Kazuya", "Avril"}},
			{Kind: model.PairingRomantic, Names: []string{"Avril", "Kazuya"}},
		},
		Tags:     []string{"Slow Burn", "slow burn"},
		Genres:   []string{"mystery"},
		Chapters: []engine.Chapter{{Title: "One", Body: "<p>a</p>"}, {Title: "Two", Body: "<p>b</p>"}},
	}
	svc, m := newTestService(t, work)
	m.categories.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "GOSICK (Anime)"}).Return(uuid.Nil, nil)
	m.categories.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "GOSICK"}).Return(gosick, nil)
	expectHomes(m, model.Category{ID: gosick})
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{gosick}, Name: "Kazuya"}).Return(kazuya, nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{gosick}, Name: "Avril"}).Return(uuid.Nil, nil)
	m.characterS.EXPECT().Create(mock.Anything, author, gosick, dto.CreateCharacterRequest{Name: "Avril"}).Return(&dto.CharacterResponse{ID: avril}, nil)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return req.Status == "draft" &&
			req.Language == "es" &&
			assert.ObjectsAreEqual([]uuid.UUID{gosick}, req.CategoryIDs) &&
			assert.ObjectsAreEqual([]string{"none_apply"}, req.Warnings) &&
			assert.ObjectsAreEqual([]string{"Slow Burn"}, req.Tags) &&
			assert.ObjectsAreEqual([]string{"Mystery"}, req.Genres) &&
			len(req.Characters) == 2 &&
			assert.ObjectsAreEqual([]dto.FanficPairingChoice{{Kind: "romantic", Members: []int{0, 1}}}, req.Pairings) &&
			req.ChapterTitle == "One"
	})).Return(created, nil)
	m.fanfics.EXPECT().CreateChapter(mock.Anything, created, author, dto.CreateChapterRequest{Title: "Two", Body: "<p>b</p>"}).Return(uuid.New(), nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{}, source())

	// then
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
	assert.Equal(t, created, got.Stories[0].ID)
	assert.Equal(t, 2, got.Stories[0].Chapters)
	assert.Empty(t, got.Failed)
}

func TestImport_AddsAFandomTheSiteDoesNotListWithTheStory(t *testing.T) {
	// given a file naming a fandom neither the site nor the outside lists know
	author, story := uuid.New(), uuid.New()
	work := engine.Work{Title: "New", Fandoms: []engine.Fandom{{Name: "Lantern Isles"}}, Characters: []engine.Character{{Name: "Avril"}}, Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, m := newTestService(t, work)
	m.categories.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "Lantern Isles"}).Return(uuid.Nil, nil)
	m.listed.EXPECT().FandomForTitleName(mock.Anything, author, []string{"Lantern Isles"}).Return(uuid.Nil, nil)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return len(req.CategoryIDs) == 0 &&
			slices.Equal(req.NewFandoms, []dto.CreateCategoryRequest{{Name: "Lantern Isles", MediaType: "other"}}) &&
			len(req.Characters) == 1 && req.Characters[0].New != nil && req.Characters[0].New.Name == "Avril" &&
			req.Characters[0].New.CategoryID == nil && req.Characters[0].New.NewFandom != nil && *req.Characters[0].New.NewFandom == 0
	})).Return(story, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{}, source())

	// then the fandom and its character travel with the story, to be made when it is saved
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
	assert.Contains(t, got.Stories[0].Notes, "Added the fandom “Lantern Isles”.")
}

func TestImport_PutsAStoryWithNoFandomInTheOneTypedOnTheImportPage(t *testing.T) {
	// given two files with no fandom, and a fandom the writer typed in
	author := uuid.New()
	typed := []dto.CreateCategoryRequest{{Name: "Lantern Isles", MediaType: "books"}}
	first := engine.Work{Title: "First", Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	second := engine.Work{Title: "Second", Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, m := newTestService(t, first, second)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return len(req.CategoryIDs) == 0 && slices.Equal(req.NewFandoms, typed)
	})).Return(uuid.New(), nil).Twice()

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{NewFandoms: typed}, source())

	// then each story carries it, and the save files the second under the one the first made
	require.NoError(t, err)
	require.Len(t, got.Stories, 2)
}

func TestImport_FilesAStoryInTheFandomTheOutsideListNames(t *testing.T) {
	// given
	author, frieren, story := uuid.New(), uuid.New(), uuid.New()
	work := engine.Work{Title: "Journey", Fandoms: []engine.Fandom{{Name: "Frieren: Beyond Journey's End"}}, Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, m := newTestService(t, work)
	m.categories.EXPECT().FindMediaByName(mock.Anything, mock.Anything).Return(uuid.Nil, nil)
	m.listed.EXPECT().FandomForTitleName(mock.Anything, author, []string{"Frieren: Beyond Journey's End"}).Return(frieren, nil)
	expectHomes(m, model.Category{ID: frieren, FromExternal: true})
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{frieren}, req.CategoryIDs)
	})).Return(story, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{}, source())

	// then
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
	assert.Equal(t, story, got.Stories[0].ID)
}

func TestImport_KeepsCharactersAListedFandomDoesNotHaveYetAsPending(t *testing.T) {
	// given a pairing of three, one of whom the fandom does not list yet
	author, znt, louise, siesta, story := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	work := engine.Work{
		Title:      "Familiar",
		Characters: []engine.Character{{Name: "Louise"}, {Name: "Saito  Hiraga"}, {Name: "Siesta"}},
		Pairings:   []engine.Pairing{{Kind: model.PairingRomantic, Names: []string{"Louise", "Saito  Hiraga", "Siesta"}}},
		Chapters:   []engine.Chapter{{Body: "<p>a</p>"}},
	}
	svc, m := newTestService(t, work)
	expectHomes(m, model.Category{ID: znt, FromExternal: true})
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{znt}, Name: "Louise"}).Return(louise, nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{znt}, Name: "Saito  Hiraga"}).Return(uuid.Nil, nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{znt}, Name: "Siesta"}).Return(siesta, nil)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return assert.ObjectsAreEqual([]dto.FanficCharacterChoice{{ID: louise}, {ID: siesta}}, req.Characters) &&
			assert.ObjectsAreEqual([]dto.FanficPairingChoice{{Kind: "romantic", Members: []int{0, 1}}}, req.Pairings)
	})).Return(story, nil)
	m.pending.EXPECT().Add(mock.Anything, spec.PendingCharacter{FanficID: story, CategoryID: znt, Name: "Saito Hiraga", Pairings: []int{0}}).Return(nil)
	m.pending.EXPECT().AttachIn(mock.Anything, znt).Return(0, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{CategoryIDs: []uuid.UUID{znt}}, source())

	// then
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
	assert.Contains(t, got.Stories[0].Notes, "1 character is waiting for the fandom's character list. Any that cannot be matched are listed on the draft for you to pick.")
}

func TestImport_AsksWhereAStoryBelongsWhenTheFileDoesNotSay(t *testing.T) {
	// given
	work := engine.Work{Title: "From Word", Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, _ := newTestService(t, work)

	// when
	got, err := svc.Import(context.Background(), uuid.New(), dto.ImportRequest{}, source())

	// then
	require.NoError(t, err)
	assert.Empty(t, got.Stories)
	assert.Equal(t, []dto.ImportFailure{{Title: "From Word", Reason: ErrNeedsCategory.Error()}}, got.Failed)
}

func TestImport_UsesTheChosenFandomForAFileWithoutOne(t *testing.T) {
	// given
	author, chosen, story := uuid.New(), uuid.New(), uuid.New()
	work := engine.Work{Title: "From Word", Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, m := newTestService(t, work)
	expectHomes(m, model.Category{ID: chosen})
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{chosen}, req.CategoryIDs)
	})).Return(story, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{CategoryIDs: []uuid.UUID{chosen}}, source())

	// then
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
}

func TestImport_StartsTheNewUniverseOnlyWhenAStoryNeedsIt(t *testing.T) {
	// given one story that names its own fandom and two that do not, and a new universe left unnamed
	author, gosick, started := uuid.New(), uuid.New(), uuid.New()
	named := engine.Work{Title: "Named", Fandoms: []engine.Fandom{{Name: "Gosick"}}, Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	first := engine.Work{Title: "First", Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	second := engine.Work{Title: "Second", Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, m := newTestService(t, named, first, second)
	m.categories.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "Gosick"}).Return(gosick, nil)
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{gosick}).Return([]model.Category{{ID: gosick}}, nil)
	m.universes.EXPECT().Create(mock.Anything, author, dto.CreateUniverseRequest{Name: "First"}).Return(&dto.CategoryResponse{ID: started, Name: "First"}, nil).Once()
	m.categories.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{started}).Return([]model.Category{{ID: started, Kind: model.CategoryKindUniverse}}, nil)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.Anything).Return(uuid.New(), nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{NewUniverse: &dto.CreateUniverseRequest{}}, source())

	// then it is started once, named after the first story without a fandom, and the next one joins it
	require.NoError(t, err)
	require.Len(t, got.Stories, 3)
	assert.NotContains(t, got.Stories[0].Notes, "Started your universe “First” to hold it.")
	assert.Contains(t, got.Stories[1].Notes, "Started your universe “First” to hold it.")
	assert.NotContains(t, got.Stories[2].Notes, "Started your universe “First” to hold it.")
}

func TestImport_RestoresABackedUpStoryWithNoFandomAsOneWithNoFandom(t *testing.T) {
	// given a backed-up story that had no fandom or universe
	author, story := uuid.New(), uuid.New()
	work := engine.Work{Title: "A Story of Its Own", NoFandom: true, Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, m := newTestService(t, work)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return len(req.CategoryIDs) == 0
	})).Return(story, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{}, source())

	// then nothing is asked for and nothing is picked
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
	assert.Empty(t, got.Failed)
}

func TestImport_PutsABackedUpStorysPicturesBackFromTheBackup(t *testing.T) {
	// given a backed-up chapter with one picture in the backup and one that could not be read
	author, story := uuid.New(), uuid.New()
	work := engine.Work{
		Title:    "Illustrated",
		NoFandom: true,
		Chapters: []engine.Chapter{{Body: `<p>a</p><img src="/uploads/story-images/lamp_1.webp" alt="Lamp"><img src="/uploads/story-images/lost_1.webp" alt="Lost">`}},
		Pictures: []engine.Picture{
			{Source: "/uploads/story-images/lamp_1.webp", File: "pictures/lamp_1.webp", Size: 4, Open: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("RIFF")), nil }},
			{Source: "/uploads/story-images/lost_1.webp", File: "pictures/lost_1.webp", Size: 4, Open: func() (io.ReadCloser, error) { return nil, engine.ErrMissingPicture }},
			{Source: "/uploads/story-images/lamp_copy.webp", File: "pictures/lamp_1.webp", Size: 4, Open: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("RIFF")), nil }},
		},
	}
	work.Chapters[0].Body += `<img src="/uploads/story-images/lamp_copy.webp" alt="Copy">`
	svc, m := newTestService(t, work)
	m.fanfics.EXPECT().UploadStoryImage(mock.Anything, author, int64(4), mock.Anything).Return("/uploads/story-images/restored_2.webp", nil).Once()
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return req.Body == `<p>a</p><img src="/uploads/story-images/restored_2.webp" alt="Lamp"><img src="" alt="Lost"><img src="/uploads/story-images/restored_2.webp" alt="Copy">`
	})).Return(story, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{}, source())

	// then the picture that could not be read is left for the writer to upload
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
	assert.Contains(t, got.Stories[0].Notes, "1 picture is waiting for you to upload it, because it linked to another site or could not be brought in. The story's contents shows its chapter, and that chapter's editor lists it.")
}

func TestImport_TellsTheWriterAboutPicturesLinkedFromOtherSites(t *testing.T) {
	// given
	author, story := uuid.New(), uuid.New()
	work := engine.Work{
		Title:    "Linked",
		NoFandom: true,
		Chapters: []engine.Chapter{
			{Body: `<p>a</p><img src="https://example.com/one.png">`},
			{Body: `<img src="https://example.com/two.png"><img src="https://example.com/three.png">`},
		},
	}
	svc, m := newTestService(t, work)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.Anything).Return(story, nil)
	m.fanfics.EXPECT().CreateChapter(mock.Anything, story, author, mock.Anything).Return(uuid.New(), nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{}, source())

	// then nothing is fetched from those sites, and the writer is told
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
	assert.Contains(t, got.Stories[0].Notes, "3 pictures are waiting for you to upload them, because they linked to other sites or could not be brought in. The story's contents shows which chapters, and each chapter's editor lists them.")
}

func TestImport_UsesTheWritersOwnOCAgainInAStoryWithNoFandom(t *testing.T) {
	// given the writer already has Avril from an earlier story with no fandom
	author, avril, story := uuid.New(), uuid.New(), uuid.New()
	work := engine.Work{Title: "Again", Characters: []engine.Character{{Name: "Avril"}, {Name: "Kazuya"}, {Name: "kazuya"}}, Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, m := newTestService(t, work)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{OwnerID: &author, Name: "Avril"}).Return(avril, nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{OwnerID: &author, Name: "Kazuya"}).Return(uuid.Nil, nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{OwnerID: &author, Name: "kazuya"}).Return(uuid.Nil, nil)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return len(req.Characters) == 2 &&
			req.Characters[0].ID == avril && req.Characters[0].New == nil &&
			req.Characters[1].New != nil && req.Characters[1].New.Name == "Kazuya"
	})).Return(story, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{NoFandom: true}, source())

	// then Avril is picked rather than made twice, and Kazuya is made once
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
}

func TestImport_RemovesAHalfImportedStory(t *testing.T) {
	// given
	author, chosen, story := uuid.New(), uuid.New(), uuid.New()
	work := engine.Work{Title: "Long", Chapters: []engine.Chapter{{Body: "<p>a</p>"}, {Body: "<p>too long</p>"}}}
	svc, m := newTestService(t, work)
	expectHomes(m, model.Category{ID: chosen})
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.Anything).Return(story, nil)
	m.fanfics.EXPECT().CreateChapter(mock.Anything, story, author, mock.Anything).Return(uuid.Nil, fanfic.ErrBodyTooLong)
	m.fanfics.EXPECT().DeleteFanfic(mock.Anything, story, author).Return(nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{CategoryIDs: []uuid.UUID{chosen}}, source())

	// then
	require.NoError(t, err)
	assert.Equal(t, []dto.ImportFailure{{Title: "Long", Reason: fanfic.ErrBodyTooLong.Error()}}, got.Failed)
}

func TestImport_RestoresABackedUpStoryIntoTheWritersOwnUniverse(t *testing.T) {
	// given
	author, existing, ida, story := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	work := engine.Work{
		Title:      "Lamps",
		Universe:   "Station Nine-Below",
		Characters: []engine.Character{{Name: "Ida Sorensen", IsOriginal: true}},
		Chapters:   []engine.Chapter{{Body: "<p>a</p>"}},
	}
	svc, m := newTestService(t, work)
	m.universes.EXPECT().ListMine(mock.Anything, author).Return([]dto.FanficCategory{{ID: existing, Name: "station nine-below", Kind: "universe"}}, nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{existing}, Name: "Ida Sorensen"}).Return(ida, nil)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return assert.ObjectsAreEqual([]uuid.UUID{existing}, req.CategoryIDs) && len(req.Characters) == 1 && req.Characters[0].ID == ida
	})).Return(story, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{}, source())

	// then
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
}

func TestManager_RefusesAFileNoEngineAccepts(t *testing.T) {
	// given
	refusing := engine.NewMockEngine(t)
	refusing.EXPECT().Accepts(mock.Anything).Return(false)

	// when
	_, _, err := NewManager(refusing).Read(context.Background(), source())

	// then
	assert.True(t, errors.Is(err, engine.ErrUnsupported))
}
