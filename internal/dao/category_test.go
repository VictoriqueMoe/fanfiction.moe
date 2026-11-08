package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func linkToOutsideTitle(t *testing.T, repos *repository.Repositories, categoryID uuid.UUID, externalID string) {
	t.Helper()

	_, err := repos.DB().ExecContext(context.Background(), `INSERT INTO external_titles (kind, external_id, media_type, title, category_id) VALUES ('anime', $1, 'anime', $1, $2)`, externalID, categoryID)
	require.NoError(t, err)
}

func TestCategoryDAO_ListHandAddedFandomsMatchesAnyNameInAnyMediaType(t *testing.T) {
	// given a hand-added game with an alias, a fandom linked to an outside title, and a film its author said is a different work
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	game, err := repos.Category.CreateMedia(ctx, spec.NewMediaCategory{MediaType: "games", Name: "Umineko no Naku Koro ni", CreatedBy: user.ID})
	require.NoError(t, err)
	require.NoError(t, repos.Category.AddAlias(ctx, game, "Uraneko"))
	linked := daotest.CreateCategory(t, repos, user.ID, "Steins;Gate")
	linkToOutsideTitle(t, repos, linked, "9253")
	_, err = repos.Category.CreateMedia(ctx, spec.NewMediaCategory{MediaType: "films", Name: "Monster", CreatedBy: user.ID, DifferentWork: true})
	require.NoError(t, err)

	tests := []struct {
		name  string
		query []string
		want  []uuid.UUID
	}{
		{name: "by its name, ignoring case", query: []string{"UMINEKO NO NAKU KORO NI"}, want: []uuid.UUID{game}},
		{name: "by an alias", query: []string{"uraneko"}, want: []uuid.UUID{game}},
		{name: "not one already linked to an outside title", query: []string{"Steins;Gate"}, want: []uuid.UUID{}},
		{name: "not one marked a different work", query: []string{"Monster"}, want: []uuid.UUID{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got, err := repos.Category.ListHandAddedFandoms(ctx, tt.query)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCategoryDAO_ListFoldableFandomsPairsHandAddedDuplicatesWithTheirListedFandom(t *testing.T) {
	// given a listed anime with an alias, its hand-added game twin, an unrelated fandom and a different work of the same name
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	anime := daotest.CreateCategory(t, repos, user.ID, "Umineko: When They Cry")
	require.NoError(t, repos.Category.AddAlias(ctx, anime, "Umineko no Naku Koro ni"))
	linkToOutsideTitle(t, repos, anime, "4896")
	game, err := repos.Category.CreateMedia(ctx, spec.NewMediaCategory{MediaType: "games", Name: "Umineko no Naku Koro ni", CreatedBy: user.ID})
	require.NoError(t, err)
	_, err = repos.Category.CreateMedia(ctx, spec.NewMediaCategory{MediaType: "games", Name: "Lanterns", CreatedBy: user.ID})
	require.NoError(t, err)
	_, err = repos.Category.CreateMedia(ctx, spec.NewMediaCategory{MediaType: "films", Name: "Umineko no Naku Koro ni", CreatedBy: user.ID, DifferentWork: true})
	require.NoError(t, err)

	// when
	got, err := repos.Category.ListFoldableFandoms(ctx)

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.CategoryMerge{{SourceID: game, TargetID: anime}}, got)
}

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
