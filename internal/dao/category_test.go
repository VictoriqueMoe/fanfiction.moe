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

func newUniverse(t *testing.T, w storyWorld, name string) uuid.UUID {
	t.Helper()

	id, err := w.repos.Category.CreateUniverse(context.Background(), spec.NewUniverse{OwnerID: w.author, Name: name})
	require.NoError(t, err)

	return id
}

func TestCategoryDAO_ListWrittenByGivesTheWritersOwnFandomsNewestFirst(t *testing.T) {
	// given the writer has stories in a universe and in GOSICK, the GOSICK one last, and someone else wrote elsewhere
	w := newStoryWorld(t)
	ctx := context.Background()
	isles := newUniverse(t, w, "Lantern Isles")
	w.story(t, "Tides", func(s *spec.NewFanfic) { s.Relations.CategoryIDs = []uuid.UUID{isles} })
	gosickStory := w.story(t, "Lanterns", nil)
	w.story(t, "Second Lanterns", nil)
	_, err := w.repos.DB().ExecContext(ctx, `UPDATE fanfics SET updated_at = NOW() + INTERVAL '1 hour' WHERE id = $1`, gosickStory)
	require.NoError(t, err)
	stranger := daotest.CreateUser(t, w.repos)
	umineko := daotest.CreateCategory(t, w.repos, stranger.ID, "Umineko")
	daotest.CreateFanfic(t, w.repos, daotest.PublishedFanfic(stranger.ID, "Rokkenjima", spec.FanficRelations{CategoryIDs: []uuid.UUID{umineko}}))

	// when
	all, allErr := w.repos.Category.ListWrittenBy(ctx, spec.CategoriesWrittenBy{UserID: w.author, Limit: 8})
	first, firstErr := w.repos.Category.ListWrittenBy(ctx, spec.CategoriesWrittenBy{UserID: w.author, Limit: 1})

	// then each fandom shows once, most recently written first, and no one else's
	require.NoError(t, allErr)
	require.NoError(t, firstErr)
	require.Len(t, all, 2)
	assert.Equal(t, w.category, all[0].ID)
	assert.Equal(t, isles, all[1].ID)
	assert.Equal(t, model.CategoryKindUniverse, all[1].Kind)
	require.Len(t, first, 1)
	assert.Equal(t, w.category, first[0].ID)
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

func TestCategoryDAO_GetByIDAndListByIDsBringTheAliases(t *testing.T) {
	// given a universe with two aliases
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	owner := daotest.CreateUser(t, repos)
	categoryID, err := repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: owner.ID, Name: "The Saltmarsh Archive"})
	require.NoError(t, err)
	require.NoError(t, repos.Category.AddAlias(ctx, categoryID, "Saltmarsh"))
	require.NoError(t, repos.Category.AddAlias(ctx, categoryID, "Archive"))

	// when
	got, getErr := repos.Category.GetByID(ctx, categoryID)
	listed, listErr := repos.Category.ListByIDs(ctx, []uuid.UUID{categoryID})

	// then
	require.NoError(t, getErr)
	require.NoError(t, listErr)
	assert.Equal(t, []string{"Archive", "Saltmarsh"}, got.Aliases)
	require.Len(t, listed, 1)
	assert.Equal(t, []string{"Archive", "Saltmarsh"}, listed[0].Aliases)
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
	require.NotNil(t, got.Universe)
	assert.Equal(t, owner.ID, got.Universe.Owner.ID)
	assert.Nil(t, got.MediaType)
}

func TestCategoryDAO_SavesDetailsAndShowsThemOnTheCategory(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	universe := newUniverse(t, w, "Lantern Isles")

	// when
	err := w.repos.Category.SaveUniverseDetails(ctx, spec.UniverseDetails{CategoryID: universe, Name: "The Lantern Isles", Tagline: "Lit from below", Overview: "Sea.", IsOpen: false})
	row, getErr := w.repos.Category.GetByID(ctx, universe)
	listed, total, listErr := w.repos.Category.ListUniverses(ctx, spec.UniversePage{Limit: 10})

	// then
	require.NoError(t, err)
	require.NoError(t, getErr)
	require.NoError(t, listErr)
	assert.Equal(t, "The Lantern Isles", row.Name)
	require.NotNil(t, row.Universe)
	assert.Equal(t, "Lit from below", row.Universe.Tagline)
	assert.False(t, row.Universe.IsOpen)
	assert.Equal(t, 1, total)
	require.Len(t, listed, 1)
	assert.Equal(t, "Lit from below", listed[0].Tagline)
}

func TestCategoryDAO_ListsOneOwnersUniverses(t *testing.T) {
	// given
	w := newStoryWorld(t)
	ctx := context.Background()
	mine := newUniverse(t, w, "Lantern Isles")
	other := daotest.CreateUser(t, w.repos)
	_, err := w.repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: other.ID, Name: "Glass Harbour"})
	require.NoError(t, err)

	// when
	listed, total, listErr := w.repos.Category.ListUniverses(ctx, spec.UniversePage{OwnerID: &w.author, Limit: 10})
	everyone, everyTotal, everyErr := w.repos.Category.ListUniverses(ctx, spec.UniversePage{Limit: 10})

	// then
	require.NoError(t, listErr)
	require.NoError(t, everyErr)
	assert.Equal(t, 1, total)
	require.Len(t, listed, 1)
	assert.Equal(t, mine, listed[0].ID)
	assert.Equal(t, 2, everyTotal)
	assert.Len(t, everyone, 2)
}

func TestCategoryDAO_KeepsAUniversesCoverUntilTheUniverseIsDeleted(t *testing.T) {
	// given a universe with a cover
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	owner := daotest.CreateUser(t, repos)
	categoryID, err := repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: owner.ID, Name: "The Saltmarsh Archive"})
	require.NoError(t, err)

	// when
	require.NoError(t, repos.Category.UpdateUniverseCover(ctx, spec.UniverseCoverUpdate{CategoryID: categoryID, ImageURL: "/uploads/universes/salt.webp"}))
	got, getErr := repos.Category.GetByID(ctx, categoryID)
	listed, listErr := repos.Category.ListByIDs(ctx, []uuid.UUID{categoryID})

	// then
	require.NoError(t, getErr)
	require.NoError(t, listErr)
	assert.Equal(t, "/uploads/universes/salt.webp", got.Universe.Cover.URL)
	require.Len(t, listed, 1)
	assert.Equal(t, "/uploads/universes/salt.webp", listed[0].Universe.Cover.URL)

	// when the universe is deleted
	require.NoError(t, repos.Category.MarkUniverseDeleted(ctx, spec.UniverseDelete{CategoryID: categoryID, UniverseID: got.Universe.ID, OwnerID: owner.ID}))
	deleted, err := repos.Category.GetByID(ctx, categoryID)

	// then its cover goes with it
	require.NoError(t, err)
	assert.Empty(t, deleted.Universe.Cover.URL)
}

func TestCategoryDAO_KeepsAUniversesCoverCaptionUntilTheUniverseIsDeleted(t *testing.T) {
	// given a universe whose cover caption credits the artist
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	owner := daotest.CreateUser(t, repos)
	categoryID, err := repos.Category.CreateUniverse(ctx, spec.NewUniverse{OwnerID: owner.ID, Name: "The Saltmarsh Archive", CoverCaption: "Art by Avril"})
	require.NoError(t, err)
	created, err := repos.Category.GetByID(ctx, categoryID)
	require.NoError(t, err)

	// when the owner changes it
	updateErr := repos.Category.UpdateUniverseDetails(ctx, spec.UniverseDetails{CategoryID: categoryID, CoverCaption: "Commissioned from Grevil"})
	got, getErr := repos.Category.GetByID(ctx, categoryID)
	listed, listErr := repos.Category.ListByIDs(ctx, []uuid.UUID{categoryID})

	// then
	require.NoError(t, updateErr)
	require.NoError(t, getErr)
	require.NoError(t, listErr)
	assert.Equal(t, "Art by Avril", created.Universe.CoverCaption)
	assert.Equal(t, "Commissioned from Grevil", got.Universe.CoverCaption)
	require.Len(t, listed, 1)
	assert.Equal(t, "Commissioned from Grevil", listed[0].Universe.CoverCaption)

	// when the universe is deleted
	require.NoError(t, repos.Category.MarkUniverseDeleted(ctx, spec.UniverseDelete{CategoryID: categoryID, UniverseID: got.Universe.ID, OwnerID: owner.ID}))
	deleted, err := repos.Category.GetByID(ctx, categoryID)

	// then its caption goes with it
	require.NoError(t, err)
	assert.Empty(t, deleted.Universe.CoverCaption)
}
