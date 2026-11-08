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

func TestCharacterDAO_ListsEveryCharacterMergedIntoOne(t *testing.T) {
	// given Kazuya was merged into Kujou, and Kujou into Kazuya Kujou
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, user.ID, "GOSICK")
	full := daotest.CreateCharacter(t, repos, gosick, user.ID, "Kazuya Kujou")
	surname := daotest.CreateCharacter(t, repos, gosick, user.ID, "Kujou")
	first := daotest.CreateCharacter(t, repos, gosick, user.ID, "Kazuya")
	daotest.CreateCharacter(t, repos, gosick, user.ID, "Victorique de Blois")
	require.NoError(t, repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: first, TargetID: surname}))
	require.NoError(t, repos.Wrangling.MergeCharacter(ctx, spec.CharacterMerge{SourceID: surname, TargetID: full}))

	// when
	got, err := repos.Character.ListMergedInto(ctx, full)

	// then
	require.NoError(t, err)
	assert.ElementsMatch(t, []uuid.UUID{surname, first}, ids(got))
}

func TestCharacterDAO_ListsAUsersOriginalsAndEveryCharacterInTheirUniverses(t *testing.T) {
	// given the writer has an original in GOSICK and a universe holding another writer's character
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	writer := daotest.CreateUser(t, repos)
	other := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, writer.ID, "GOSICK")
	universe, err := repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: writer.ID, Name: "Saubure"})
	require.NoError(t, err)
	original, err := repos.Character.Create(ctx, spec.NewCharacter{CategoryID: gosick, Name: "Rosalind", IsOriginal: true, OwnerID: &writer.ID, Status: "reviewed", CreatedBy: writer.ID})
	require.NoError(t, err)
	visitor, err := repos.Character.Create(ctx, spec.NewCharacter{CategoryID: universe, Name: "Wanderer", IsOriginal: true, OwnerID: &other.ID, Status: "reviewed", CreatedBy: other.ID})
	require.NoError(t, err)
	_, err = repos.Character.Create(ctx, spec.NewCharacter{CategoryID: gosick, Name: "Elsewhere", IsOriginal: true, OwnerID: &other.ID, Status: "reviewed", CreatedBy: other.ID})
	require.NoError(t, err)
	daotest.CreateCharacter(t, repos, gosick, writer.ID, "Victorique de Blois")

	// when
	got, err := repos.Character.ListOfUser(ctx, writer.ID)

	// then
	require.NoError(t, err)
	assert.ElementsMatch(t, []uuid.UUID{original, visitor}, ids(got))
}

func ids(characters []model.CharacterSummary) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(characters))
	for _, character := range characters {
		out = append(out, character.ID)
	}

	return out
}

func TestCharacterDAO_NameTakenOnlyLooksInsideThatFandom(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, user.ID, "GOSICK")
	other := daotest.CreateCategory(t, repos, user.ID, "Victorian Romance Emma")
	daotest.CreateCharacter(t, repos, gosick, user.ID, "Victorique de Blois")

	// when
	inGosick, gosickErr := repos.Character.NameTaken(ctx, gosick, "victorique de blois")
	inOther, otherErr := repos.Character.NameTaken(ctx, other, "Victorique de Blois")

	// then
	require.NoError(t, gosickErr)
	require.NoError(t, otherErr)
	assert.True(t, inGosick)
	assert.False(t, inOther)
}
