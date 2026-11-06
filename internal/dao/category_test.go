package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryDAO_MediaNameTakenMatchesNamesAndAliasesIgnoringCase(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	gosick := daotest.CreateCategory(t, repos, user.ID, "GOSICK")
	_, err := repos.DB().ExecContext(ctx, `INSERT INTO category_aliases (category_id, alias) VALUES ($1, 'ゴシック')`, gosick)
	require.NoError(t, err)

	tests := []struct {
		name      string
		mediaType string
		query     string
		taken     bool
	}{
		{name: "the name in another case", mediaType: "anime", query: "gosick", taken: true},
		{name: "an alias in any script", mediaType: "anime", query: "ゴシック", taken: true},
		{name: "the same name in another media type", mediaType: "books", query: "GOSICK", taken: false},
		{name: "a merely similar name", mediaType: "anime", query: "Gosick Red", taken: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			taken, err := repos.Category.MediaNameTaken(ctx, tt.mediaType, tt.query)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.taken, taken)
		})
	}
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
