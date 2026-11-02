package search

import (
	"context"
	"testing"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestQuickSearch_KeepsAtMostThePageLimitOfEachKindAndAddsItsURL(t *testing.T) {
	// given a name and an alias source each returned their best fandoms
	repo := repository.NewMockSearchRepository(t)
	svc := NewService(repo)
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

func TestQuickSearch_ABlankQueryNeverReachesTheDatabase(t *testing.T) {
	// given
	svc := NewService(repository.NewMockSearchRepository(t))

	// when
	got, err := svc.QuickSearch(context.Background(), "   ", nil, spec.SearchScope{}, bounds.NewPage(3, 0))

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestParseTypes_KeepsOnlyKnownTypesOnce(t *testing.T) {
	// given
	svc := NewService(repository.NewMockSearchRepository(t))

	// when
	got := svc.ParseTypes("fandom, character,fandom,nonsense")

	// then
	assert.Equal(t, []model.SearchEntityType{model.SearchEntityFandom, model.SearchEntityCharacter}, got)
	assert.Nil(t, svc.ParseTypes("all"))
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
