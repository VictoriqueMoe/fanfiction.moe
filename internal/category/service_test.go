package category

import (
	"context"
	"testing"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T) (Service, *repository.MockCategoryRepository) {
	t.Helper()

	repo := repository.NewMockCategoryRepository(t)
	blocks := block.NewMockService(t)
	blocks.EXPECT().GetBlockedIDs(mock.Anything, mock.Anything).Return(nil, nil).Maybe()

	return NewService(repo, contentfilter.New(slursrule.New()), blocks), repo
}

func TestBrowse_CountsEveryShelfForTheReaderWithoutTheAuthorsTheyBlocked(t *testing.T) {
	// given a reader who reads Spanish only and blocked one author
	repo := repository.NewMockCategoryRepository(t)
	blocks := block.NewMockService(t)
	svc := NewService(repo, contentfilter.New(slursrule.New()), blocks)
	reader := spec.Reader{ID: uuid.New(), Languages: []string{"es"}}
	blocked := []uuid.UUID{uuid.New()}
	counts := spec.CatalogueCounts{Reader: reader, ExcludeUserIDs: blocked}
	blocks.EXPECT().GetBlockedIDs(mock.Anything, reader.ID).Return(blocked, nil)
	repo.EXPECT().ListMediaTypes(mock.Anything, counts).Return([]model.MediaType{{Slug: "anime", StoryCount: 3, HiddenCount: 5}}, nil)
	repo.EXPECT().CountUniverses(mock.Anything, counts).Return(model.MediaType{StoryCount: 1, HiddenCount: 2}, nil)
	repo.EXPECT().CountWithoutFandom(mock.Anything, counts).Return(model.MediaType{StoryCount: 4}, nil)

	// when
	got, err := svc.Browse(context.Background(), reader)

	// then
	require.NoError(t, err)
	assert.Equal(t, 3, got.MediaTypes[0].StoryCount)
	assert.Equal(t, 5, got.MediaTypes[0].HiddenCount)
	assert.Equal(t, 2, got.Universes.HiddenCount)
	assert.Equal(t, 4, got.NoFandom.StoryCount)
}

func TestCheckNewMedia_MakesNothingForANameNobodyHasTaken(t *testing.T) {
	// given
	svc, repo := newTestService(t)
	actor := uuid.New()
	repo.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "Gosick"}).Return(uuid.Nil, nil)
	repo.EXPECT().MediaNameTaken(mock.Anything, "anime", "Gosick").Return(false, nil)

	// when
	fandom, existing, err := svc.CheckNewMedia(context.Background(), actor, dto.CreateCategoryRequest{Name: "  Gosick ", MediaType: "anime"})

	// then CreateMedia is never expected, so the mock fails the test if it is called
	require.NoError(t, err)
	assert.Nil(t, existing)
	assert.Equal(t, spec.NewMediaCategory{MediaType: "anime", Name: "Gosick", CreatedBy: actor}, fandom)
}

func TestCheckNewMedia_HandsBackTheFandomAlreadyHereUnderAnyMediaType(t *testing.T) {
	// given the name is taken by a fandom filed under another media type
	svc, repo := newTestService(t)
	actor := uuid.New()
	existing := uuid.New()
	repo.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "Umineko no Naku Koro ni"}).Return(existing, nil)
	repo.EXPECT().GetByID(mock.Anything, existing).Return(&model.Category{ID: existing, Name: "Umineko: When They Cry", Kind: model.CategoryKindMedia, Status: model.ReviewStatusReviewed}, nil)

	// when
	_, got, err := svc.CheckNewMedia(context.Background(), actor, dto.CreateCategoryRequest{Name: "Umineko no Naku Koro ni", MediaType: "games"})

	// then nothing new is made
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, existing, got.ID)
	assert.True(t, got.AlreadyExisted)
}

func TestCheckNewMedia_ADifferentWorkStillCannotShareANameInsideOneMediaType(t *testing.T) {
	// given the trimmed name is already a fandom or one of its aliases in that media type
	svc, repo := newTestService(t)
	repo.EXPECT().MediaNameTaken(mock.Anything, "anime", "Gosick").Return(true, nil)

	// when
	_, _, err := svc.CheckNewMedia(context.Background(), uuid.New(), dto.CreateCategoryRequest{Name: "  Gosick ", MediaType: "anime", DifferentWork: true})

	// then
	assert.ErrorIs(t, err, ErrAlreadyExists)
}

func TestListWrittenBy_AsksForTheWritersFandomsUpToThePage(t *testing.T) {
	// given
	svc, repo := newTestService(t)
	writer, fandom := uuid.New(), uuid.New()
	repo.EXPECT().ListWrittenBy(mock.Anything, spec.CategoriesWrittenBy{UserID: writer, Limit: 8}).
		Return([]model.Category{{ID: fandom, Kind: model.CategoryKindMedia, Name: "GOSICK"}}, nil)

	// when
	got, err := svc.ListWrittenBy(context.Background(), writer, bounds.NewPage(8, 0))

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, fandom, got[0].ID)
	assert.Equal(t, "GOSICK", got[0].Name)
}

func TestListByMediaType_KeepsOnlyALetterTheCatalogueFilesUnder(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "a lower case letter", raw: "g", want: "G"},
		{name: "names that do not start with a letter", raw: "#", want: "#"},
		{name: "more than one letter", raw: "GG", want: ""},
		{name: "a letter the catalogue has no tab for", raw: "é", want: ""},
		{name: "no letter", raw: "", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given a reader who hides Mature stories
			svc, repo := newTestService(t)
			viewer := spec.Reader{ID: uuid.New(), HidesMature: true}
			repo.EXPECT().GetMediaTypeTotals(mock.Anything, spec.MediaTypeTotalsLookup{Slug: "anime", Reader: viewer}).Return(&model.MediaType{Slug: "anime", CategoryCount: 9, StoryCount: 40}, nil)
			repo.EXPECT().ListByMediaType(mock.Anything, spec.MediaCategoryListing{MediaType: "anime", Reader: viewer, Letter: tc.want, Sort: spec.CategorySortStories, Limit: 20}).Return(nil, 0, nil)
			repo.EXPECT().Aliases(mock.Anything, mock.Anything).Return(nil, nil)

			// when
			got, err := svc.ListByMediaType(context.Background(), "anime", viewer, dto.MediaTypeCategoriesQuery{Letter: tc.raw}, bounds.NewPage(20, 0))

			// then the totals come from the stored counts, whatever is filtered
			require.NoError(t, err)
			assert.Equal(t, 9, got.MediaType.CategoryCount)
			assert.Equal(t, 40, got.MediaType.StoryCount)
		})
	}
}

func TestListByMediaType_TurnsTheAskedSortIntoAnOrder(t *testing.T) {
	tests := []struct {
		name      string
		sort      string
		direction string
		want      spec.CategorySort
		ascending bool
	}{
		{name: "most stories first unless asked", want: spec.CategorySortStories},
		{name: "an unknown sort falls back to stories", sort: "kudos", want: spec.CategorySortStories},
		{name: "fewest stories first", sort: "popular", direction: "asc", want: spec.CategorySortStories, ascending: true},
		{name: "most followed first unless asked", sort: "followers", want: spec.CategorySortFollowers},
		{name: "least followed first", sort: "followers", direction: "asc", want: spec.CategorySortFollowers, ascending: true},
		{name: "names run A to Z unless asked", sort: "name", want: spec.CategorySortName, ascending: true},
		{name: "names run Z to A", sort: "name", direction: "desc", want: spec.CategorySortName},
		{name: "newest fandoms first unless asked", sort: "created", want: spec.CategorySortCreated},
		{name: "oldest fandoms first", sort: "created", direction: "asc", want: spec.CategorySortCreated, ascending: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, repo := newTestService(t)
			repo.EXPECT().GetMediaTypeTotals(mock.Anything, mock.Anything).Return(&model.MediaType{Slug: "anime"}, nil)
			repo.EXPECT().ListByMediaType(mock.Anything, spec.MediaCategoryListing{MediaType: "anime", Sort: tc.want, Ascending: tc.ascending, Limit: 20}).Return([]model.CategorySummary{}, 0, nil)
			repo.EXPECT().Aliases(mock.Anything, mock.Anything).Return(nil, nil)

			// when
			_, err := svc.ListByMediaType(context.Background(), "anime", spec.Reader{}, dto.MediaTypeCategoriesQuery{Sort: tc.sort, Direction: tc.direction}, bounds.NewPage(20, 0))

			// then
			require.NoError(t, err)
		})
	}
}

func TestListByMediaType_PassesTheSearchAndPageThrough(t *testing.T) {
	// given
	svc, repo := newTestService(t)
	repo.EXPECT().GetMediaTypeTotals(mock.Anything, mock.Anything).Return(&model.MediaType{Slug: "anime"}, nil)
	repo.EXPECT().ListByMediaType(mock.Anything, spec.MediaCategoryListing{MediaType: "anime", Sort: spec.CategorySortName, Ascending: true, Search: "wolf", Limit: 50, Offset: 100}).Return([]model.CategorySummary{}, 7, nil)
	repo.EXPECT().Aliases(mock.Anything, mock.Anything).Return(nil, nil)

	// when
	got, err := svc.ListByMediaType(context.Background(), "anime", spec.Reader{}, dto.MediaTypeCategoriesQuery{Sort: "name", Search: "wolf"}, bounds.NewPage(50, 100))

	// then
	require.NoError(t, err)
	assert.Equal(t, 7, got.Total)
	assert.Equal(t, 50, got.Limit)
	assert.Equal(t, 100, got.Offset)
}

func TestListByMediaType_SaysWhenTheMediaTypeIsUnknown(t *testing.T) {
	// given
	svc, repo := newTestService(t)
	repo.EXPECT().GetMediaTypeTotals(mock.Anything, mock.Anything).Return(nil, nil)

	// when
	_, err := svc.ListByMediaType(context.Background(), "radio", spec.Reader{ID: uuid.New()}, dto.MediaTypeCategoriesQuery{}, bounds.NewPage(20, 0))

	// then
	assert.ErrorIs(t, err, ErrUnknownMediaType)
}
