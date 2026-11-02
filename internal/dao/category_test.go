package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func matchNames(matches []model.CategoryMatchRow) []string {
	names := make([]string, 0, len(matches))
	for _, match := range matches {
		names = append(names, match.Name)
	}

	return names
}

func TestCategoryDAO_SearchRanksExactThenPrefixThenWordStartThenSimilar(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	daotest.CreateCategory(t, repos, user.ID, "Gosick")
	daotest.CreateCategory(t, repos, user.ID, "Gosick Red")
	daotest.CreateCategory(t, repos, user.ID, "Lady Gosick")
	daotest.CreateCategory(t, repos, user.ID, "Gozick")
	daotest.CreateCategory(t, repos, user.ID, "Agosickian Tales")

	// when
	matches, err := repos.Category.Search(ctx, spec.CategorySearch{Query: "Go-Sick", Limit: 10})

	// then the exact name leads, mid-word substrings are never suggested
	require.NoError(t, err)
	assert.Equal(t, []string{"Gosick", "Gosick Red", "Lady Gosick", "Gozick"}, matchNames(matches))
	assert.Equal(t, 0, matches[0].Rank)
}

func TestCategoryDAO_SearchMatchesAliasesInAnyScript(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, user.ID, "GOSICK")
	_, err := repos.DB().ExecContext(ctx, `INSERT INTO category_aliases (category_id, alias) VALUES ($1, 'ゴシック')`, gosick)
	require.NoError(t, err)

	// when
	matches, err := repos.Category.Search(ctx, spec.CategorySearch{Query: "ゴシック", Limit: 10})

	// then
	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, gosick, matches[0].ID)
	assert.Equal(t, 0, matches[0].Rank)
}

func TestCategoryDAO_CreateMediaRefusesADuplicateNameInTheSameMediaType(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)
	daotest.CreateCategory(t, repos, user.ID, "Mushishi")

	// when
	_, err := repos.Category.CreateMedia(context.Background(), spec.NewMediaCategory{MediaType: "anime", Name: "MUSHISHI", CreatedBy: user.ID})

	// then
	assert.ErrorIs(t, err, daoerr.ErrConflict)
}

func TestCategoryDAO_CreateMediaRefusesAnUnknownMediaType(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	user := daotest.CreateUser(t, repos)

	// when
	_, err := repos.Category.CreateMedia(context.Background(), spec.NewMediaCategory{MediaType: "podcasts", Name: "Welcome to Night Vale", CreatedBy: user.ID})

	// then
	assert.ErrorIs(t, err, daoerr.ErrNotFound)
}

func TestCategoryDAO_CreateUniverseFilesItAsAReviewedUniverseCategory(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	owner := daotest.CreateUser(t, repos)

	// when
	categoryID, err := repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: owner.ID, Name: "The Saltmarsh Archive"})

	// then
	require.NoError(t, err)
	got, err := repos.Category.GetByID(ctx, categoryID)
	require.NoError(t, err)
	assert.Equal(t, model.CategoryKindUniverse, got.Kind)
	assert.Equal(t, model.ReviewStatusReviewed, got.Status)
	require.NotNil(t, got.UniverseOwnerID)
	assert.Equal(t, owner.ID, *got.UniverseOwnerID)
	assert.Nil(t, got.MediaType)
}

func TestCategoryDAO_MergeMovesStoriesAndCharactersAndKeepsTheOldNameAsAnAlias(t *testing.T) {
	// given a duplicate fandom with its own story and two characters, one of which the target already has
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	target := daotest.CreateCategory(t, repos, user.ID, "Fullmetal Alchemist")
	source := daotest.CreateCategory(t, repos, user.ID, "FMA")
	targetEd := daotest.CreateCharacter(t, repos, target, user.ID, "Edward Elric")
	sourceEd := daotest.CreateCharacter(t, repos, source, user.ID, "Edward Elric")
	sourceAl := daotest.CreateCharacter(t, repos, source, user.ID, "Alphonse Elric")
	story := daotest.CreateFanfic(t, repos, daotest.PublishedFanfic(user.ID, "Equivalent Exchange", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{source},
		Characters:  []spec.FanficCharacterChoice{{CharacterID: sourceEd}, {CharacterID: sourceAl}},
	}))

	// when
	err := repos.Category.Merge(ctx, spec.CategoryMerge{SourceID: source, TargetID: target})

	// then
	require.NoError(t, err)

	merged, err := repos.Category.GetByID(ctx, source)
	require.NoError(t, err)
	require.NotNil(t, merged.MergedInto)
	assert.Equal(t, target, *merged.MergedInto)

	aliases, err := repos.Category.Aliases(ctx, []uuid.UUID{target})
	require.NoError(t, err)
	assert.Equal(t, []string{"FMA"}, aliases[target])

	relations, err := repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	require.NoError(t, err)
	require.Len(t, relations.Categories[story], 1)
	assert.Equal(t, target, relations.Categories[story][0].ID)
	characterIDs := []uuid.UUID{relations.Characters[story][0].ID, relations.Characters[story][1].ID}
	assert.ElementsMatch(t, []uuid.UUID{targetEd, sourceAl}, characterIDs)

	al, err := repos.Category.GetCharacter(ctx, sourceAl)
	require.NoError(t, err)
	assert.Equal(t, target, al.CategoryID)
}

func TestCategoryDAO_SearchCharactersStaysInsideTheChosenCategories(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, user.ID, "GOSICK")
	other := daotest.CreateCategory(t, repos, user.ID, "Victorian Romance Emma")
	victorique := daotest.CreateCharacter(t, repos, gosick, user.ID, "Victorique de Blois")
	daotest.CreateCharacter(t, repos, other, user.ID, "Victoria Jones")

	// when
	matches, err := repos.Category.SearchCharacters(ctx, spec.CharacterSearch{CategoryIDs: []uuid.UUID{gosick}, Query: "Vic", Limit: 10})

	// then
	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, victorique, matches[0].ID)
}
