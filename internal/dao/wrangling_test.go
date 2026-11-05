package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryDAO_ListsUnreviewedFandomsWithSimilarNames(t *testing.T) {
	// given a typo of an existing fandom
	w := newStoryWorld(t)
	ctx := context.Background()
	typo := daotest.CreateCategory(t, w.repos, w.author, "GOSIK")

	// when
	rows, total, err := w.repos.Category.ListUnreviewed(ctx, spec.WranglingPage{Limit: 20})
	similar, similarErr := w.repos.Category.SimilarCategories(ctx, []uuid.UUID{typo})

	// then
	require.NoError(t, err)
	require.NoError(t, similarErr)
	assert.Equal(t, 2, total)
	require.Len(t, rows, 2)
	require.NotEmpty(t, similar[typo])
	assert.Equal(t, w.category, similar[typo][0].ID)
}

func TestCategoryDAO_RejectRefilesStoriesAndCharactersThenForgetsTheName(t *testing.T) {
	// given a story filed in a typo fandom, with a character from it
	w := newStoryWorld(t)
	ctx := context.Background()
	typo := daotest.CreateCategory(t, w.repos, w.author, "GOSIK")
	stray := daotest.CreateCharacter(t, w.repos, typo, w.author, "Cecile Lafitte")
	story := w.story(t, "Misfiled", func(s *spec.NewFanfic) {
		s.Relations.CategoryIDs = []uuid.UUID{typo}
		s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: stray}}
	})

	// when
	affected, err := w.repos.Category.Reject(ctx, spec.CategoryReject{SourceID: typo, TargetID: w.category})
	relations, relErr := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	gone, goneErr := w.repos.Category.GetByID(ctx, typo)
	moved, movedErr := w.repos.Category.GetCharacter(ctx, stray)
	taken, takenErr := w.repos.Category.MediaNameTaken(ctx, "anime", "GOSIK")

	// then
	require.NoError(t, err)
	require.NoError(t, relErr)
	require.NoError(t, movedErr)
	require.NoError(t, takenErr)
	require.Len(t, affected, 1)
	assert.Equal(t, story, affected[0].FanficID)
	require.Len(t, relations.Categories[story], 1)
	assert.Equal(t, w.category, relations.Categories[story][0].ID)
	require.NoError(t, goneErr)
	assert.Nil(t, gone)
	assert.Equal(t, w.category, moved.CategoryID)
	assert.False(t, taken, "a rejected name is not kept as an alias")
}

func TestCategoryDAO_RenameKeepsTheOldNameAsAnAlias(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	typo := daotest.CreateCategory(t, w.repos, w.author, "Umineko no Naku Koro")

	// when
	err := w.repos.Category.Rename(ctx, spec.CategoryRename{ID: typo, Name: "Umineko no Naku Koro ni"})
	aliases, aliasErr := w.repos.Category.Aliases(ctx, []uuid.UUID{typo})
	clash := w.repos.Category.Rename(ctx, spec.CategoryRename{ID: typo, Name: "GOSICK"})

	// then
	require.NoError(t, err)
	require.NoError(t, aliasErr)
	assert.Equal(t, []string{"Umineko no Naku Koro"}, aliases[typo])
	assert.ErrorIs(t, clash, daoerr.ErrConflict)
}

func TestCategoryDAO_RejectCharacterTakesItOffItsStories(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	story := w.story(t, "Tagged", func(s *spec.NewFanfic) {
		s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.avril}, {CharacterID: w.kazuya}}
	})

	// when
	affected, err := w.repos.Category.RejectCharacter(ctx, w.avril)
	relations, relErr := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	gone, goneErr := w.repos.Category.GetCharacter(ctx, w.avril)

	// then
	require.NoError(t, err)
	require.NoError(t, relErr)
	require.Len(t, affected, 1)
	require.Len(t, relations.Characters[story], 1)
	assert.Equal(t, w.kazuya, relations.Characters[story][0].ID)
	require.NoError(t, goneErr)
	assert.Nil(t, gone)
}

func TestCategoryDAO_FindsFandomsAndCharactersByNameOrAlias(t *testing.T) {
	// given a fandom renamed so its first name became an alias
	w := newStoryWorld(t)
	ctx := context.Background()
	require.NoError(t, w.repos.Category.Rename(ctx, spec.CategoryRename{ID: w.category, Name: "Gosick"}))
	require.NoError(t, w.repos.Category.RenameCharacter(ctx, spec.CharacterRename{ID: w.kazuya, Name: "Kazuya Kujo"}))

	// when
	byAlias, aliasErr := w.repos.Category.FindMediaByName(ctx, spec.CategoryNameLookup{Name: "gosick"})
	wrongType, typeErr := w.repos.Category.FindMediaByName(ctx, spec.CategoryNameLookup{Name: "GOSICK", MediaType: "books"})
	character, charErr := w.repos.Category.FindCharacterByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{w.category}, Name: "kazuya kujou"})

	// then
	require.NoError(t, aliasErr)
	require.NoError(t, typeErr)
	require.NoError(t, charErr)
	assert.Equal(t, w.category, byAlias)
	assert.Equal(t, uuid.Nil, wrongType)
	assert.Equal(t, w.kazuya, character)
}

func TestCategoryDAO_MoveCharacterKeepsItOnItsStories(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	other := daotest.CreateCategory(t, w.repos, w.author, "Umineko no Naku Koro ni")
	story := w.story(t, "Crossed", func(s *spec.NewFanfic) {
		s.Relations.Characters = []spec.FanficCharacterChoice{{CharacterID: w.grevil}}
	})

	// when
	moved, err := w.repos.Category.MoveCharacter(ctx, spec.CharacterMove{ID: w.grevil, CategoryID: other})
	relations, relErr := w.repos.Fanfic.GetRelationsBatch(ctx, []uuid.UUID{story})
	row, rowErr := w.repos.Category.GetCharacter(ctx, w.grevil)

	// then
	require.NoError(t, err)
	require.NoError(t, relErr)
	require.NoError(t, rowErr)
	assert.True(t, moved)
	assert.Equal(t, other, row.CategoryID)
	require.Len(t, relations.Characters[story], 1)
	assert.Equal(t, w.grevil, relations.Characters[story][0].ID)
}
