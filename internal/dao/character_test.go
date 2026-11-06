package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
