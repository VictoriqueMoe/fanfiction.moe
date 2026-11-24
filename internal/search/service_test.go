package search

import (
	"context"
	"testing"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestQuickSearch_KeepsAtMostThePageLimitOfEachKindAndAddsItsURL(t *testing.T) {
	// given a name and an alias source each returned their best fandoms
	repo := repository.NewMockSearchRepository(t)
	blocks := block.NewMockService(t)
	svc := NewService(repo, repository.NewMockCategoryRepository(t), blocks)
	blocks.EXPECT().GetBlockedIDs(mock.Anything, uuid.Nil).Return(nil, nil)
	repo.EXPECT().QuickSearch(mock.Anything, spec.QuickSearchQuery{Query: "gosick", PerTypeLimit: 2}).Return([]model.SearchResult{
		{EntityType: model.SearchEntityFandom, ID: "a", Title: "GOSICK"},
		{EntityType: model.SearchEntityCharacter, ID: "b", Title: "Kazuya Kujou"},
		{EntityType: model.SearchEntityFandom, ID: "c", Title: "GOSICK RED"},
		{EntityType: model.SearchEntityFandom, ID: "d", Title: "Gosick Blue"},
	}, nil)

	// when
	got, err := svc.QuickSearch(context.Background(), "  gosick ", nil, spec.SearchScope{}, bounds.NewPage(2, 0))

	// then
	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, "/categories/a", got[0].URL)
	assert.Equal(t, "/characters/b", got[1].URL)
	assert.Equal(t, "/categories/c", got[2].URL)
}

func TestQuickSearch_LeavesOutAuthorsTheReaderBlocked(t *testing.T) {
	// given
	repo := repository.NewMockSearchRepository(t)
	blocks := block.NewMockService(t)
	svc := NewService(repo, repository.NewMockCategoryRepository(t), blocks)
	reader, blocked := uuid.New(), uuid.New()
	blocks.EXPECT().GetBlockedIDs(mock.Anything, reader).Return([]uuid.UUID{blocked}, nil)
	repo.EXPECT().QuickSearch(mock.Anything, spec.QuickSearchQuery{
		SearchScope:  spec.SearchScope{ViewerID: reader, Languages: []string{"es"}, ExcludeUserIDs: []uuid.UUID{blocked}},
		Query:        "gosick",
		PerTypeLimit: 2,
	}).Return(nil, nil)

	// when
	_, err := svc.QuickSearch(context.Background(), "gosick", nil, spec.SearchScope{ViewerID: reader, Languages: []string{"es"}}, bounds.NewPage(2, 0))

	// then
	require.NoError(t, err)
}

func TestSearch_GivesEachFandomAndUniverseTheStoriesTheReaderCanSee(t *testing.T) {
	// given a fandom, a universe and a title in the results
	repo := repository.NewMockSearchRepository(t)
	categories := repository.NewMockCategoryRepository(t)
	blocks := block.NewMockService(t)
	svc := NewService(repo, categories, blocks)
	reader, blocked, fandom, universe := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	scope := spec.SearchScope{ViewerID: reader, Languages: []string{"en"}}
	blocks.EXPECT().GetBlockedIDs(mock.Anything, reader).Return([]uuid.UUID{blocked}, nil)
	repo.EXPECT().Search(mock.Anything, mock.Anything).Return([]model.SearchResult{
		{EntityType: model.SearchEntityFandom, ID: fandom.String(), Title: "M*A*S*H"},
		{EntityType: model.SearchEntityTitle, ID: "film:Q494722", Title: "M*A*S*H"},
		{EntityType: model.SearchEntityUniverse, ID: universe.String(), Title: "Lantern Isles"},
	}, nil)
	categories.EXPECT().ListVisibleStoryCounts(mock.Anything, spec.VisibleStoriesLookup{
		CategoryIDs:    []uuid.UUID{fandom, universe},
		ReaderID:       reader,
		Languages:      []string{"en"},
		ExcludeUserIDs: []uuid.UUID{blocked},
	}).Return(map[uuid.UUID]model.VisibleStories{fandom: {StoryCount: 4, HiddenCount: 1}, universe: {StoryCount: 2}}, nil)

	// when
	got, err := svc.Search(context.Background(), "M*A*S*H", nil, scope, bounds.NewPage(8, 0))

	// then
	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, &model.VisibleStories{StoryCount: 4, HiddenCount: 1}, got[0].Stories)
	assert.Nil(t, got[1].Stories)
	assert.Equal(t, &model.VisibleStories{StoryCount: 2}, got[2].Stories)
}

func TestQuickSearch_ABlankQueryNeverReachesTheDatabase(t *testing.T) {
	// given
	svc := NewService(repository.NewMockSearchRepository(t), repository.NewMockCategoryRepository(t), block.NewMockService(t))

	// when
	got, err := svc.QuickSearch(context.Background(), "   ", nil, spec.SearchScope{}, bounds.NewPage(3, 0))

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestParseTypes_KeepsOnlyKnownTypesOnce(t *testing.T) {
	// given
	svc := NewService(repository.NewMockSearchRepository(t), repository.NewMockCategoryRepository(t), block.NewMockService(t))

	// when
	got := svc.ParseTypes("fandom, character,fandom,nonsense")

	// then
	assert.Equal(t, []model.SearchEntityType{model.SearchEntityFandom, model.SearchEntityCharacter}, got)
	assert.Nil(t, svc.ParseTypes("all"))
}

func TestBuildURL_SendsAMemberToTheirProfile(t *testing.T) {
	// given
	member := model.SearchResult{EntityType: model.SearchEntityUser, ID: uuid.NewString(), Title: "Lantern Glass", AuthorUsername: "lanternglass"}

	// when
	got := BuildURL(member)

	// then
	assert.Equal(t, "/users/lanternglass", got)
}

func TestEveryRegisteredSourceHasAURLBuilder(t *testing.T) {
	// given
	types := AllEntityTypes()

	// when
	missing := make([]model.SearchEntityType, 0)
	for _, entity := range types {
		if _, ok := urlBuilders[entity]; !ok {
			missing = append(missing, entity)
		}
	}

	// then
	assert.Empty(t, missing)
}
