package character

import (
	"context"
	"testing"

	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/subscription"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T) (Service, *repository.MockCharacterRepository, *repository.MockCategoryRepository) {
	t.Helper()

	repo := repository.NewMockCharacterRepository(t)
	categories := repository.NewMockCategoryRepository(t)
	names := category.NewService(categories, contentfilter.New(slursrule.New()))

	return NewService(repo, categories, names, subscription.NewMockService(t)), repo, categories
}

func TestCreate_OnlyTheOwnerAddsToAUniverse(t *testing.T) {
	// given
	svc, _, categories := newTestService(t)
	owner := uuid.New()
	universe := uuid.New()
	categories.EXPECT().GetByID(mock.Anything, universe).Return(&model.Category{ID: universe, Kind: model.CategoryKindUniverse, Universe: &model.CategoryUniverse{Owner: model.UserSummary{ID: owner}}}, nil)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), universe, dto.CreateCharacterRequest{Name: "Ser Ambrose"})

	// then
	assert.ErrorIs(t, err, ErrNotUniverseOwner)
}

func TestCreate_RefusesATypedCanonCharacterInAListedFandom(t *testing.T) {
	// given a fandom whose characters come from an outside list
	svc, _, categories := newTestService(t)
	fandom := uuid.New()
	categories.EXPECT().GetByID(mock.Anything, fandom).Return(&model.Category{ID: fandom, Kind: model.CategoryKindMedia, FromExternal: true}, nil)

	// when
	_, err := svc.Create(context.Background(), uuid.New(), fandom, dto.CreateCharacterRequest{Name: "Louise V"})

	// then
	assert.ErrorIs(t, err, ErrListedFandom)
}

func TestCreate_AllowsATypedCanonCharacterWhileTheListIsStillComing(t *testing.T) {
	// given a listed fandom whose characters have not arrived yet
	svc, repo, categories := newTestService(t)
	fandom := uuid.New()
	categories.EXPECT().GetByID(mock.Anything, fandom).Return(&model.Category{ID: fandom, Kind: model.CategoryKindMedia, FromExternal: true, ExternalLoading: true}, nil)
	created := uuid.New()
	repo.EXPECT().NameTaken(mock.Anything, fandom, "Fern").Return(false, nil)
	repo.EXPECT().Create(mock.Anything, mock.MatchedBy(func(c spec.NewCharacter) bool {
		return c.Name == "Fern" && !c.IsOriginal && c.CategoryID == fandom
	})).Return(created, nil)
	repo.EXPECT().GetByID(mock.Anything, created).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: created, CategoryID: fandom, Name: "Fern"}}, nil)
	// when
	_, err := svc.Create(context.Background(), uuid.New(), fandom, dto.CreateCharacterRequest{Name: "Fern"})

	// then it is a canon character, joined with the list when that arrives
	require.NoError(t, err)
}

func TestCreate_AnOriginalCharacterIsCreditedToItsCreator(t *testing.T) {
	// given
	svc, repo, categories := newTestService(t)
	creator := uuid.New()
	fandom := uuid.New()
	id := uuid.New()
	categories.EXPECT().GetByID(mock.Anything, fandom).Return(&model.Category{ID: fandom, Kind: model.CategoryKindMedia}, nil)
	repo.EXPECT().Create(mock.Anything, spec.NewCharacter{
		CategoryID: fandom,
		Name:       "Avril's cousin",
		IsOriginal: true,
		OwnerID:    &creator,
		Status:     model.ReviewStatusReviewed,
		CreatedBy:  creator,
	}).Return(id, nil)
	repo.EXPECT().GetByID(mock.Anything, id).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: id, CategoryID: fandom, Name: "Avril's cousin", IsOriginal: true, Owner: &model.UserSummary{ID: creator}}}, nil)

	// when
	got, err := svc.Create(context.Background(), creator, fandom, dto.CreateCharacterRequest{Name: "Avril's cousin", IsOriginal: true})

	// then
	require.NoError(t, err)
	require.NotNil(t, got.Owner)
	assert.Equal(t, creator, got.Owner.ID)
}

func TestGet_FollowsAMergeToTheCharacterItWasMergedInto(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	old := uuid.New()
	kept := uuid.New()
	repo.EXPECT().GetByID(mock.Anything, old).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: old, Name: "Kazuya", MergedInto: &kept}}, nil)
	repo.EXPECT().GetByID(mock.Anything, kept).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: kept, Name: "Kazuya Kujou", Status: model.ReviewStatusReviewed}, Aliases: []string{"Kazuya"}}, nil)

	// when
	got, err := svc.Get(context.Background(), old)

	// then
	require.NoError(t, err)
	assert.Equal(t, kept, got.ID)
	assert.Equal(t, "Kazuya Kujou", got.Name)
	assert.Equal(t, []string{"Kazuya"}, got.Aliases)
}

func TestGet_ReportsAMissingCharacter(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	id := uuid.New()
	repo.EXPECT().GetByID(mock.Anything, id).Return(nil, nil)

	// when
	_, err := svc.Get(context.Background(), id)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}
