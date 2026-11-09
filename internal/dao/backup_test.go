package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	appdb "fanfiction.moe/internal/db"
	"fanfiction.moe/internal/db/dbtest"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackup_ADumpRestoresIntoAnEmptyDatabaseTheAppCanUse(t *testing.T) {
	// given a story in a fandom whose name the site indexes in short runs of characters
	w := newStoryWorld(t)
	fandom := daotest.CreateCategory(t, w.repos, w.author, "ゴシック")
	w.story(t, "Harbour", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{fandom} })

	var source string
	require.NoError(t, w.repos.DB().QueryRowContext(context.Background(), `SELECT current_database()`).Scan(&source))

	restored, target := dbtest.NewEmptyDatabase(t)

	// when
	dbtest.RestoreDump(t, source, target)

	// then the stored columns came back and the app has no migrations left to run
	var (
		vector  string
		stories int
	)
	err := restored.QueryRowContext(context.Background(), `SELECT unspaced_vector::text, story_count FROM categories WHERE name = 'ゴシック'`).Scan(&vector, &stories)
	require.NoError(t, err)
	assert.Contains(t, vector, "ゴシ")
	assert.Equal(t, 1, stories)
	require.NoError(t, appdb.Migrate(restored))
}
