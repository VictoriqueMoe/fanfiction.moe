package category

import (
	"context"
	"testing"

	"fanfiction.moe/internal/authz"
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

func newTestService(t *testing.T) (Service, *repository.MockCategoryRepository, *authz.MockService, *repository.MockAuditLogRepository) {
	t.Helper()

	repo := repository.NewMockCategoryRepository(t)
	authzSvc := authz.NewMockService(t)
	audit := repository.NewMockAuditLogRepository(t)

	return NewService(repo, audit, authzSvc, contentfilter.New(slursrule.New())), repo, authzSvc, audit
}

func TestCreateMedia_RefusesANameThatAlreadyExistsUnderAnotherSpelling(t *testing.T) {
	// given the folded name matches an existing fandom or one of its aliases
	svc, repo, _, _ := newTestService(t)
	repo.EXPECT().Search(mock.Anything, spec.CategorySearch{Query: "Gosick", Kind: model.CategoryKindMedia, MediaType: "anime", Limit: 1}).
		Return([]model.CategoryMatchRow{{ID: uuid.New(), Name: "GOSICK", Rank: 0}}, nil)

	// when
	_, err := svc.CreateMedia(context.Background(), uuid.New(), dto.CreateCategoryRequest{Name: "  Gosick ", MediaType: "anime"})

	// then
	assert.ErrorIs(t, err, ErrAlreadyExists)
}

func TestCreateMedia_AllowsANameThatIsOnlySimilar(t *testing.T) {
	// given
	svc, repo, _, _ := newTestService(t)
	actor := uuid.New()
	id := uuid.New()
	repo.EXPECT().Search(mock.Anything, mock.Anything).Return([]model.CategoryMatchRow{{ID: uuid.New(), Name: "Gosick Red", Rank: 1}}, nil)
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

func TestCreateCharacter_OnlyTheOwnerAddsToAUniverse(t *testing.T) {
	// given
	svc, repo, _, _ := newTestService(t)
	owner := uuid.New()
	universe := uuid.New()
	repo.EXPECT().GetByID(mock.Anything, universe).Return(&model.CategoryRow{ID: universe, Kind: model.CategoryKindUniverse, UniverseOwnerID: &owner}, nil)

	// when
	_, err := svc.CreateCharacter(context.Background(), uuid.New(), universe, dto.CreateCharacterRequest{Name: "Ser Ambrose"})

	// then
	assert.ErrorIs(t, err, ErrNotUniverseOwner)
}

func TestCreateCharacter_AnOriginalCharacterIsCreditedToItsCreator(t *testing.T) {
	// given
	svc, repo, _, _ := newTestService(t)
	creator := uuid.New()
	fandom := uuid.New()
	id := uuid.New()
	repo.EXPECT().GetByID(mock.Anything, fandom).Return(&model.CategoryRow{ID: fandom, Kind: model.CategoryKindMedia}, nil)
	repo.EXPECT().CreateCharacter(mock.Anything, spec.NewCharacter{
		CategoryID: fandom,
		Name:       "Avril's cousin",
		IsOriginal: true,
		OwnerID:    &creator,
		Status:     model.ReviewStatusReviewed,
		CreatedBy:  creator,
	}).Return(id, nil)
	repo.EXPECT().GetCharacter(mock.Anything, id).Return(&model.CharacterRow{ID: id, CategoryID: fandom, Name: "Avril's cousin", IsOriginal: true, OwnerID: &creator}, nil)

	// when
	got, err := svc.CreateCharacter(context.Background(), creator, fandom, dto.CreateCharacterRequest{Name: "Avril's cousin", IsOriginal: true})

	// then
	require.NoError(t, err)
	require.NotNil(t, got.Owner)
	assert.Equal(t, creator, got.Owner.ID)
}

func TestMerge_NeedsTheWranglingPermission(t *testing.T) {
	// given
	svc, _, authzSvc, _ := newTestService(t)
	actor := uuid.New()
	authzSvc.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(false)

	// when
	err := svc.Merge(context.Background(), actor, uuid.New(), uuid.New())

	// then
	assert.ErrorIs(t, err, ErrForbidden)
}

func TestMerge_RefusesAUniverse(t *testing.T) {
	// given
	svc, repo, authzSvc, _ := newTestService(t)
	actor := uuid.New()
	source := uuid.New()
	target := uuid.New()
	authzSvc.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	repo.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{source, target}).Return([]model.CategoryRow{
		{ID: source, Kind: model.CategoryKindUniverse},
		{ID: target, Kind: model.CategoryKindMedia},
	}, nil)

	// when
	err := svc.Merge(context.Background(), actor, source, target)

	// then
	assert.ErrorIs(t, err, ErrCannotMerge)
}

func TestMerge_MergesAndAuditsIt(t *testing.T) {
	// given
	svc, repo, authzSvc, audit := newTestService(t)
	actor := uuid.New()
	source := uuid.New()
	target := uuid.New()
	authzSvc.EXPECT().Can(mock.Anything, actor, authz.PermWrangleCategories).Return(true)
	repo.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{source, target}).Return([]model.CategoryRow{
		{ID: source, Kind: model.CategoryKindMedia},
		{ID: target, Kind: model.CategoryKindMedia},
	}, nil)
	repo.EXPECT().Merge(mock.Anything, spec.CategoryMerge{SourceID: source, TargetID: target}).Return(nil)
	audit.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	// when
	err := svc.Merge(context.Background(), actor, source, target)

	// then
	assert.NoError(t, err)
}

func TestGetCharacter_FollowsAMergeToTheCharacterItWasMergedInto(t *testing.T) {
	// given
	svc, repo, _, _ := newTestService(t)
	old := uuid.New()
	kept := uuid.New()
	repo.EXPECT().GetCharacter(mock.Anything, old).Return(&model.CharacterRow{ID: old, Name: "Kazuya", MergedInto: &kept}, nil)
	repo.EXPECT().GetCharacter(mock.Anything, kept).Return(&model.CharacterRow{ID: kept, Name: "Kazuya Kujou", Status: model.ReviewStatusReviewed}, nil)
	repo.EXPECT().CharacterAliases(mock.Anything, []uuid.UUID{kept}).Return(map[uuid.UUID][]string{kept: {"Kazuya"}}, nil)

	// when
	got, err := svc.GetCharacter(context.Background(), old)

	// then
	require.NoError(t, err)
	assert.Equal(t, kept, got.ID)
	assert.Equal(t, "Kazuya Kujou", got.Name)
	assert.Equal(t, []string{"Kazuya"}, got.Aliases)
}

func TestGetCharacter_ReportsAMissingCharacter(t *testing.T) {
	// given
	svc, repo, _, _ := newTestService(t)
	id := uuid.New()
	repo.EXPECT().GetCharacter(mock.Anything, id).Return(nil, nil)

	// when
	_, err := svc.GetCharacter(context.Background(), id)

	// then
	assert.ErrorIs(t, err, ErrCharacterNotFound)
}
