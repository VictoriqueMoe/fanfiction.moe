package category

import (
	"context"
	"testing"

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

	return NewService(repo, contentfilter.New(slursrule.New())), repo
}

func TestCreateMedia_ADifferentWorkStillCannotShareANameInsideOneMediaType(t *testing.T) {
	// given the trimmed name is already a fandom or one of its aliases in that media type
	svc, repo := newTestService(t)
	repo.EXPECT().MediaNameTaken(mock.Anything, "anime", "Gosick").Return(true, nil)

	// when
	_, err := svc.CreateMedia(context.Background(), uuid.New(), dto.CreateCategoryRequest{Name: "  Gosick ", MediaType: "anime", DifferentWork: true})

	// then
	assert.ErrorIs(t, err, ErrAlreadyExists)
}

func TestCreateMedia_HandsBackTheFandomAlreadyHereUnderAnyMediaType(t *testing.T) {
	// given the name is taken by a fandom filed under another media type
	svc, repo := newTestService(t)
	actor := uuid.New()
	existing := uuid.New()
	repo.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "Umineko no Naku Koro ni"}).Return(existing, nil)
	repo.EXPECT().GetByID(mock.Anything, existing).Return(&model.CategoryRow{ID: existing, Name: "Umineko: When They Cry", Kind: model.CategoryKindMedia, Status: model.ReviewStatusReviewed}, nil)
	repo.EXPECT().Aliases(mock.Anything, []uuid.UUID{existing}).Return(map[uuid.UUID][]string{}, nil)

	// when
	got, err := svc.CreateMedia(context.Background(), actor, dto.CreateCategoryRequest{Name: "Umineko no Naku Koro ni", MediaType: "games"})

	// then nothing new is made
	require.NoError(t, err)
	assert.Equal(t, existing, got.ID)
	assert.True(t, got.AlreadyExisted)
}

func TestCreateMedia_ADifferentWorkIsMadeAndRemembered(t *testing.T) {
	// given a film sharing its name with a manga, and an author who says it is a different work
	svc, repo := newTestService(t)
	actor := uuid.New()
	id := uuid.New()
	repo.EXPECT().MediaNameTaken(mock.Anything, "films", "Monster").Return(false, nil)
	repo.EXPECT().CreateMedia(mock.Anything, spec.NewMediaCategory{MediaType: "films", Name: "Monster", CreatedBy: actor, DifferentWork: true}).Return(id, nil)
	repo.EXPECT().GetByID(mock.Anything, id).Return(&model.CategoryRow{ID: id, Name: "Monster", Kind: model.CategoryKindMedia, Status: model.ReviewStatusUnreviewed}, nil)
	repo.EXPECT().Aliases(mock.Anything, []uuid.UUID{id}).Return(map[uuid.UUID][]string{}, nil)

	// when
	got, err := svc.CreateMedia(context.Background(), actor, dto.CreateCategoryRequest{Name: "Monster", MediaType: "films", DifferentWork: true})

	// then
	require.NoError(t, err)
	assert.False(t, got.AlreadyExisted)
}

func TestCreateMedia_AllowsANameNobodyHasTaken(t *testing.T) {
	// given
	svc, repo := newTestService(t)
	actor := uuid.New()
	id := uuid.New()
	repo.EXPECT().FindMediaByName(mock.Anything, spec.CategoryNameLookup{Name: "Gosick"}).Return(uuid.Nil, nil)
	repo.EXPECT().MediaNameTaken(mock.Anything, "anime", "Gosick").Return(false, nil)
	repo.EXPECT().CreateMedia(mock.Anything, spec.NewMediaCategory{MediaType: "anime", Name: "Gosick", CreatedBy: actor}).Return(id, nil)
	repo.EXPECT().GetByID(mock.Anything, id).Return(&model.CategoryRow{ID: id, Name: "Gosick", Kind: model.CategoryKindMedia, Status: model.ReviewStatusUnreviewed}, nil)
	repo.EXPECT().Aliases(mock.Anything, []uuid.UUID{id}).Return(map[uuid.UUID][]string{}, nil)

	// when
	got, err := svc.CreateMedia(context.Background(), actor, dto.CreateCategoryRequest{Name: "Gosick", MediaType: "anime"})

	// then it is usable at once and waits for a wrangler
	require.NoError(t, err)
	assert.Equal(t, model.ReviewStatusUnreviewed, got.Status)
	assert.Equal(t, []string{}, got.Aliases)
}
