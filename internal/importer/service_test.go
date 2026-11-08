package importer

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"fanfiction.moe/internal/category"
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
		categorySv *category.MockService
		universes  *universe.MockService
		characterS *character.MockService
		fanfics    *fanfic.MockService
		listed     *listed.MockService
		pending    *repository.MockPendingCharacterRepository
	}
)

func newTestService(t *testing.T, works ...engine.Work) (Service, *testMocks) {
	t.Helper()

	m := &testMocks{
		engine:     engine.NewMockEngine(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		categorySv: category.NewMockService(t),
		universes:  universe.NewMockService(t),
		characterS: character.NewMockService(t),
		fanfics:    fanfic.NewMockService(t),
		listed:     listed.NewMockService(t),
		pending:    repository.NewMockPendingCharacterRepository(t),
	}
	m.engine.EXPECT().Accepts(mock.Anything).Return(true)
	m.engine.EXPECT().Name().Return("test").Maybe()
	m.engine.EXPECT().Read(mock.Anything, mock.Anything).Return(works, nil)
	m.fanfics.EXPECT().GetLanguages(mock.Anything).Return([]dto.LanguageResponse{{Code: "en", Name: "English"}, {Code: "es", Name: "Spanish"}}, nil)
	m.fanfics.EXPECT().GetGenres(mock.Anything).Return(&dto.GenreListResponse{Genres: []string{"Mystery", "Romance"}}, nil)

	return NewService(NewManager(m.engine), m.categories, m.characters, m.pending, m.categorySv, m.universes, m.characterS, m.fanfics, m.listed), m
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
	group := 1
	work := engine.Work{
		Title:      "The Grey Wolf",
		Rating:     "teen",
		Language:   "Spanish",
		Warnings:   []string{"none_apply", "not_a_warning"},
		Fandoms:    []engine.Fandom{{Name: "GOSICK (Anime)"}},
		Characters: []engine.Character{{Name: "Kazuya", PairingGroup: &group}, {Name: "Avril"}},
		Tags:       []string{"Slow Burn", "slow burn"},
		Genres:     []string{"mystery"},
		Chapters:   []engine.Chapter{{Title: "One", Body: "<p>a</p>"}, {Title: "Two", Body: "<p>b</p>"}},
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
			len(req.Characters) == 2 && req.Characters[0].PairingGroup == nil &&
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

func TestImport_AddsAFandomNeitherTheSiteNorTheOutsideListsKnow(t *testing.T) {
	// given
	author, created, story := uuid.New(), uuid.New(), uuid.New()
	work := engine.Work{Title: "New", Fandoms: []engine.Fandom{{Name: "Lantern Isles"}}, Chapters: []engine.Chapter{{Body: "<p>a</p>"}}}
	svc, m := newTestService(t, work)
	m.categories.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "Lantern Isles"}).Return(uuid.Nil, nil)
	m.listed.EXPECT().FandomForTitleName(mock.Anything, author, []string{"Lantern Isles"}).Return(uuid.Nil, nil)
	m.categorySv.EXPECT().CreateMedia(mock.Anything, author, dto.CreateCategoryRequest{Name: "Lantern Isles", MediaType: "other"}).Return(&dto.CategoryResponse{ID: created, Name: "Lantern Isles"}, nil)
	expectHomes(m, model.Category{ID: created})
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.Anything).Return(story, nil)

	// when
	got, err := svc.Import(context.Background(), author, dto.ImportRequest{}, source())

	// then
	require.NoError(t, err)
	require.Len(t, got.Stories, 1)
	assert.Contains(t, got.Stories[0].Notes, "Added the fandom “Lantern Isles”.")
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
	// given
	author, znt, louise, story := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	one, other := 1, 1
	work := engine.Work{
		Title:      "Familiar",
		Characters: []engine.Character{{Name: "Louise", PairingGroup: &one}, {Name: "Saito  Hiraga", PairingGroup: &other}},
		Chapters:   []engine.Chapter{{Body: "<p>a</p>"}},
	}
	svc, m := newTestService(t, work)
	expectHomes(m, model.Category{ID: znt, FromExternal: true})
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{znt}, Name: "Louise"}).Return(louise, nil)
	m.characters.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{znt}, Name: "Saito  Hiraga"}).Return(uuid.Nil, nil)
	m.fanfics.EXPECT().CreateFanfic(mock.Anything, author, mock.MatchedBy(func(req dto.CreateFanficRequest) bool {
		return len(req.Characters) == 1 && req.Characters[0].ID == louise && req.Characters[0].PairingGroup != nil && *req.Characters[0].PairingGroup == 0
	})).Return(story, nil)
	pairing := 0
	m.pending.EXPECT().Add(mock.Anything, spec.PendingCharacter{FanficID: story, CategoryID: znt, Name: "Saito Hiraga", PairingGroup: &pairing}).Return(nil)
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
