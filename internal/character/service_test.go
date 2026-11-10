package character

import (
	"context"
	"testing"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T) (Service, *repository.MockCharacterRepository, *repository.MockCategoryRepository) {
	t.Helper()

	svc, repo, categories, _ := newTestServiceWithSubscriptions(t)

	return svc, repo, categories
}

func newTestServiceWithSubscriptions(t *testing.T) (Service, *repository.MockCharacterRepository, *repository.MockCategoryRepository, *repository.MockSubscriptionRepository) {
	t.Helper()

	repo := repository.NewMockCharacterRepository(t)
	categories := repository.NewMockCategoryRepository(t)
	followed := repository.NewMockSubscriptionRepository(t)
	names := category.NewService(categories, contentfilter.New(slursrule.New()))

	return NewService(repo, categories, followed, names, subscription.NewMockService(t), comment.NewMockService(t), upload.NewMockService(t), settings.NewMockService(t)), repo, categories, followed
}

func TestCheckNew_ACharacterWithNoFandomIsTheWritersOwnOriginal(t *testing.T) {
	// given a character for a story with no fandom or universe
	svc, _, _ := newTestService(t)
	actor := uuid.New()

	// when
	got, err := svc.CheckNew(context.Background(), actor, nil, dto.CreateCharacterRequest{Name: " Ser  Ambrose "})

	// then nothing is looked up, and it belongs to its writer
	require.NoError(t, err)
	assert.Equal(t, spec.NewCharacter{Name: "Ser Ambrose", IsOriginal: true, OwnerID: &actor, Status: model.ReviewStatusReviewed, CreatedBy: actor}, got)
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

func TestCheckNew_AddsACanonCharacterMissingFromAListedFandomForWrangling(t *testing.T) {
	// given a fandom whose official list has arrived without this character
	svc, repo, _ := newTestService(t)
	actor := uuid.New()
	fandom := &model.Category{ID: uuid.New(), Kind: model.CategoryKindMedia, FromExternal: true}
	repo.EXPECT().NameTaken(mock.Anything, fandom.ID, "Riddle Rosehearts").Return(false, nil)

	// when
	got, err := svc.CheckNew(context.Background(), actor, fandom, dto.CreateCharacterRequest{Name: "Riddle Rosehearts"})

	// then it joins the fandom's canon cast, waiting to be wrangled
	require.NoError(t, err)
	assert.Equal(t, spec.NewCharacter{CategoryID: &fandom.ID, Name: "Riddle Rosehearts", Status: model.ReviewStatusUnreviewed, CreatedBy: actor}, got)
}

func TestCheckNew_RefusesACanonCharacterAListedFandomAlreadyHas(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	fandom := &model.Category{ID: uuid.New(), Kind: model.CategoryKindMedia, FromExternal: true}
	repo.EXPECT().NameTaken(mock.Anything, fandom.ID, "Leona Kingscholar").Return(true, nil)

	// when
	_, err := svc.CheckNew(context.Background(), uuid.New(), fandom, dto.CreateCharacterRequest{Name: "Leona Kingscholar"})

	// then
	assert.ErrorIs(t, err, category.ErrAlreadyExists)
}

func TestCreate_AllowsATypedCanonCharacterWhileTheListIsStillComing(t *testing.T) {
	// given a listed fandom whose characters have not arrived yet
	svc, repo, categories := newTestService(t)
	fandom := uuid.New()
	categories.EXPECT().GetByID(mock.Anything, fandom).Return(&model.Category{ID: fandom, Kind: model.CategoryKindMedia, FromExternal: true, ExternalLoading: true}, nil)
	created := uuid.New()
	repo.EXPECT().NameTaken(mock.Anything, fandom, "Fern").Return(false, nil)
	repo.EXPECT().Create(mock.Anything, mock.MatchedBy(func(c spec.NewCharacter) bool {
		return c.Name == "Fern" && !c.IsOriginal && c.CategoryID != nil && *c.CategoryID == fandom
	})).Return(created, nil)
	repo.EXPECT().GetByID(mock.Anything, created).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: created, CategoryID: &fandom, Name: "Fern"}}, nil)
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
		CategoryID: &fandom,
		Name:       "Avril's cousin",
		IsOriginal: true,
		OwnerID:    &creator,
		Status:     model.ReviewStatusReviewed,
		CreatedBy:  creator,
	}).Return(id, nil)
	repo.EXPECT().GetByID(mock.Anything, id).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: id, CategoryID: &fandom, Name: "Avril's cousin", IsOriginal: true, Owner: &model.UserSummary{ID: creator}}}, nil)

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
	got, err := svc.Get(context.Background(), old, uuid.Nil)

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
	_, err := svc.Get(context.Background(), id, uuid.Nil)

	// then
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGet_LetsTheUniverseOwnerEditItsCharacters(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	owner := uuid.New()
	id, other := uuid.New(), uuid.New()
	character := &model.Character{
		CharacterSummary: model.CharacterSummary{ID: id, CategoryID: new(uuid.New()), Name: "Mira", IsOriginal: true},
		Backstory:        "<p>Born at low tide.</p>",
		Aliases:          []string{"Mirabel"},
		UniverseOwnerID:  &owner,
		Relationships: []model.CharacterRelationship{
			{CharacterID: id, RelatedID: other, Label: "sister of", CharacterName: "Mira", RelatedName: "Juno"},
			{CharacterID: other, RelatedID: id, Label: "rival of", CharacterName: "Juno", RelatedName: "Mira"},
		},
	}
	repo.EXPECT().GetByID(mock.Anything, id).Return(character, nil)

	// when
	got, err := svc.Get(context.Background(), id, owner)

	// then everything comes from the one character it asked for
	require.NoError(t, err)
	assert.True(t, got.CanEdit)
	assert.Equal(t, "<p>Born at low tide.</p>", got.Backstory)
	assert.Equal(t, []string{"Mirabel"}, got.Aliases)
	assert.Equal(t, []dto.CharacterRelationshipResponse{
		{ID: other, Name: "Juno", Label: "sister of", Direction: "to"},
		{ID: other, Name: "Juno", Label: "rival of", Direction: "from"},
	}, got.Relationships)
}

func TestSetRelationships_RefusesACharacterFromElsewhere(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	owner := uuid.New()
	character := &model.Character{
		CharacterSummary: model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New()), IsOriginal: true, Owner: &model.UserSummary{ID: owner}},
		UniverseOwnerID:  &owner,
	}
	stranger := model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New())}
	repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	repo.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{stranger.ID}).Return([]model.CharacterSummary{stranger}, nil)

	// when
	err := svc.SetRelationships(context.Background(), character.ID, owner, dto.CharacterRelationshipsRequest{
		Relationships: []dto.CharacterRelationshipRequest{{RelatedID: stranger.ID, Label: "friend of"}},
	})

	// then
	assert.ErrorIs(t, err, ErrBadRelationship)
}

func TestSetRelationships_LinksCharactersThatShareAHome(t *testing.T) {
	owner := uuid.New()
	fandom := uuid.New()
	tests := []struct {
		name     string
		homeOf   func() *uuid.UUID
		relative func(model.CharacterSummary) model.CharacterSummary
	}{
		{
			name:   "the same fandom",
			homeOf: func() *uuid.UUID { return new(fandom) },
			relative: func(c model.CharacterSummary) model.CharacterSummary {
				return model.CharacterSummary{ID: uuid.New(), CategoryID: new(fandom)}
			},
		},
		{
			name:   "no fandom, by the same writer",
			homeOf: func() *uuid.UUID { return nil },
			relative: func(c model.CharacterSummary) model.CharacterSummary {
				return model.CharacterSummary{ID: uuid.New(), IsOriginal: true, Owner: &model.UserSummary{ID: owner}}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, repo, _ := newTestService(t)
			character := &model.Character{
				CharacterSummary: model.CharacterSummary{ID: uuid.New(), CategoryID: tc.homeOf(), IsOriginal: true, Owner: &model.UserSummary{ID: owner}},
			}
			relative := tc.relative(character.CharacterSummary)
			repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
			repo.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{relative.ID}).Return([]model.CharacterSummary{relative}, nil)
			repo.EXPECT().ReplaceRelationships(mock.Anything, spec.CharacterRelationships{
				CharacterID:   character.ID,
				Relationships: []spec.CharacterRelationship{{RelatedID: relative.ID, Label: "friend of"}},
			}).Return(nil)

			// when
			err := svc.SetRelationships(context.Background(), character.ID, owner, dto.CharacterRelationshipsRequest{
				Relationships: []dto.CharacterRelationshipRequest{{RelatedID: relative.ID, Label: "friend of"}},
			})

			// then
			require.NoError(t, err)
		})
	}
}

func TestUpdateProfile_RefusesAWriterWhoDoesNotOwnTheCharacter(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	creator := uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New()), IsOriginal: true, Owner: &model.UserSummary{ID: creator}}}
	repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)

	// when
	err := svc.UpdateProfile(context.Background(), character.ID, uuid.New(), dto.CharacterProfileRequest{Description: "Mine"})

	// then
	assert.ErrorIs(t, err, ErrNotOwner)
}

func TestUpdateProfile_SavesToTheCharacterAMergedOneWentInto(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	owner := uuid.New()
	old, kept := uuid.New(), uuid.New()
	repo.EXPECT().GetByID(mock.Anything, old).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: old, MergedInto: &kept}}, nil)
	repo.EXPECT().GetByID(mock.Anything, kept).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: kept, IsOriginal: true, Owner: &model.UserSummary{ID: owner}}}, nil)
	repo.EXPECT().UpdateProfile(mock.Anything, spec.CharacterProfile{ID: kept, Description: "Tidied"}).Return(nil)

	// when
	err := svc.UpdateProfile(context.Background(), old, owner, dto.CharacterProfileRequest{Description: " Tidied "})

	// then
	require.NoError(t, err)
}

func TestPairings_ShowsWhichOfACharactersPairingsYouFollow(t *testing.T) {
	// given Kazuya is paired with Victorique, whom you follow him with, and with Avril, which nobody has followed yet
	svc, repo, _, followed := newTestServiceWithSubscriptions(t)
	me, kazuya, victorique, avril, pairingID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	page := bounds.NewPage(0, 0)
	repo.EXPECT().ListPairings(mock.Anything, spec.CharacterPairingPage{CharacterID: kazuya, Limit: page.Limit(), Offset: page.Offset()}).Return([]model.CharacterPairing{
		{PartnerID: victorique, PartnerName: "Victorique de Blois", StoryCount: 3},
		{PartnerID: avril, PartnerName: "Avril Bradley", StoryCount: 1},
	}, nil)
	repo.EXPECT().CountPairings(mock.Anything, spec.CharacterPairingPage{CharacterID: kazuya, Limit: page.Limit(), Offset: page.Offset()}).Return(2, nil)
	withVictorique := spec.NewPairing(kazuya, victorique)
	repo.EXPECT().ListPairingsFor(mock.Anything, []spec.Pairing{withVictorique, spec.NewPairing(kazuya, avril)}).Return([]model.Pairing{
		{ID: pairingID, First: model.PairingMember{CharacterID: withVictorique.FirstCharacterID}, Second: model.PairingMember{CharacterID: withVictorique.SecondCharacterID}},
	}, nil)
	followed.EXPECT().ListSubscribedTargets(mock.Anything, spec.SubscriptionLookup{UserID: me, Kind: spec.SubscriptionPairing, TargetIDs: []uuid.UUID{pairingID}}).Return([]uuid.UUID{pairingID}, nil)

	// when
	got, err := svc.Pairings(context.Background(), me, kazuya, "", page)

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, got.Total)
	assert.Equal(t, []dto.CharacterPairingResponse{
		{PartnerID: victorique, PartnerName: "Victorique de Blois", StoryCount: 3, PairingID: &pairingID, Following: true},
		{PartnerID: avril, PartnerName: "Avril Bradley", StoryCount: 1},
	}, got.Pairings)
}
