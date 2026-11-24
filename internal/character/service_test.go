package character

import (
	"context"
	"fmt"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/contentfilter"
	slursrule "fanfiction.moe/internal/contentfilter/rules/slurs"
	"fanfiction.moe/internal/daoerr"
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
	blocks := block.NewMockService(t)
	blocks.EXPECT().GetBlockedIDs(mock.Anything, mock.Anything).Return(nil, nil).Maybe()
	names := category.NewService(categories, contentfilter.New(slursrule.New()), blocks)
	staff := authz.NewMockService(t)
	staff.EXPECT().Can(mock.Anything, mock.Anything, mock.Anything).Return(false).Maybe()

	return NewService(repo, categories, followed, repository.NewMockWranglingRepository(t), repository.NewMockAuditLogRepository(t), names, subscription.NewMockService(t), comment.NewMockService(t), upload.NewMockService(t), settings.NewMockService(t), staff, blocks), repo, categories, followed
}

type canonMocks struct {
	repo      *repository.MockCharacterRepository
	wrangling *repository.MockWranglingRepository
	authz     *authz.MockService
}

func newCanonTestService(t *testing.T) (Service, canonMocks) {
	t.Helper()

	m := canonMocks{
		repo:      repository.NewMockCharacterRepository(t),
		wrangling: repository.NewMockWranglingRepository(t),
		authz:     authz.NewMockService(t),
	}
	categories := repository.NewMockCategoryRepository(t)
	blocks := block.NewMockService(t)
	names := category.NewService(categories, contentfilter.New(slursrule.New()), blocks)
	svc := NewService(m.repo, categories, repository.NewMockSubscriptionRepository(t), m.wrangling, repository.NewMockAuditLogRepository(t), names, subscription.NewMockService(t), comment.NewMockService(t), upload.NewMockService(t), settings.NewMockService(t), m.authz, blocks)

	return svc, m
}

func fandomOC(owner, fandom uuid.UUID, name string) *model.Character {
	return &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), CategoryID: &fandom, Name: name, IsOriginal: true, Owner: &model.UserSummary{ID: owner}}}
}

func TestMakeCanon_TheCreatorTurnsTheirOCIntoAFandomCharacter(t *testing.T) {
	// given an OC called Hyuna in a fandom whose cast has no Hyuna
	svc, m := newCanonTestService(t)
	owner, fandom := uuid.New(), uuid.New()
	hyuna := fandomOC(owner, fandom, "Hyuna")
	m.repo.EXPECT().GetByID(mock.Anything, hyuna.ID).Return(hyuna, nil)
	m.repo.EXPECT().FindByName(mock.Anything, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{fandom}, Name: "Hyuna"}).Return(hyuna.ID, nil)
	m.repo.EXPECT().MakeCanon(mock.Anything, hyuna.ID).Return(true, nil)

	// when
	got, err := svc.MakeCanon(context.Background(), hyuna.ID, owner)

	// then the same character stays, now part of the cast
	require.NoError(t, err)
	assert.Equal(t, hyuna.ID, got)
}

func TestMakeCanon_JoinsTheFandomCharacterOfTheSameName(t *testing.T) {
	// given the fandom already lists Luka
	svc, m := newCanonTestService(t)
	owner, fandom, listed := uuid.New(), uuid.New(), uuid.New()
	luka := fandomOC(owner, fandom, "Luka")
	m.repo.EXPECT().GetByID(mock.Anything, luka.ID).Return(luka, nil)
	m.repo.EXPECT().FindByName(mock.Anything, mock.Anything).Return(listed, nil)
	m.repo.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{listed}).Return([]model.CharacterSummary{{ID: listed, CategoryID: &fandom, Name: "Luka"}}, nil)
	m.wrangling.EXPECT().MergeCharacter(mock.Anything, spec.CharacterMerge{SourceID: luka.ID, TargetID: listed}).Return(nil)

	// when
	got, err := svc.MakeCanon(context.Background(), luka.ID, owner)

	// then the OC is joined into the listed Luka
	require.NoError(t, err)
	assert.Equal(t, listed, got)
}

func TestMakeCanon_AnotherWritersOCOfTheSameNameIsNoClash(t *testing.T) {
	// given the only other Mizi in the fandom is someone else's OC
	svc, m := newCanonTestService(t)
	owner, fandom, otherOC := uuid.New(), uuid.New(), uuid.New()
	mizi := fandomOC(owner, fandom, "Mizi")
	m.repo.EXPECT().GetByID(mock.Anything, mizi.ID).Return(mizi, nil)
	m.repo.EXPECT().FindByName(mock.Anything, mock.Anything).Return(otherOC, nil)
	m.repo.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{otherOC}).Return([]model.CharacterSummary{{ID: otherOC, CategoryID: &fandom, Name: "Mizi", IsOriginal: true}}, nil)
	m.repo.EXPECT().MakeCanon(mock.Anything, mizi.ID).Return(true, nil)

	// when
	got, err := svc.MakeCanon(context.Background(), mizi.ID, owner)

	// then
	require.NoError(t, err)
	assert.Equal(t, mizi.ID, got)
}

func TestMakeCanon_AWranglerCanDoItForAnyonesOC(t *testing.T) {
	// given
	svc, m := newCanonTestService(t)
	owner, wrangler, fandom := uuid.New(), uuid.New(), uuid.New()
	sua := fandomOC(owner, fandom, "Sua")
	m.repo.EXPECT().GetByID(mock.Anything, sua.ID).Return(sua, nil)
	m.authz.EXPECT().Can(mock.Anything, wrangler, authz.PermWrangleCategories).Return(true)
	m.repo.EXPECT().FindByName(mock.Anything, mock.Anything).Return(uuid.Nil, nil)
	m.repo.EXPECT().MakeCanon(mock.Anything, sua.ID).Return(true, nil)

	// when
	_, err := svc.MakeCanon(context.Background(), sua.ID, wrangler)

	// then
	require.NoError(t, err)
}

func TestMakeCanon_NobodyElseCan(t *testing.T) {
	// given
	svc, m := newCanonTestService(t)
	owner, stranger, fandom := uuid.New(), uuid.New(), uuid.New()
	till := fandomOC(owner, fandom, "Till")
	m.repo.EXPECT().GetByID(mock.Anything, till.ID).Return(till, nil)
	m.authz.EXPECT().Can(mock.Anything, stranger, authz.PermWrangleCategories).Return(false)

	// when
	_, err := svc.MakeCanon(context.Background(), till.ID, stranger)

	// then
	require.ErrorIs(t, err, ErrNotOwner)
}

func TestMakeCanon_OnlyAnOCInAFandomQualifies(t *testing.T) {
	owner, home := uuid.New(), uuid.New()
	for _, tc := range []struct {
		name      string
		character *model.Character
	}{
		{"a fandom character", &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), CategoryID: &home, Name: "Ivan"}}},
		{"an OC in a universe", &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), CategoryID: &home, Name: "Avril", IsOriginal: true, Owner: &model.UserSummary{ID: owner}}, UniverseOwnerID: &owner}},
		{"an OC with no fandom", &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Ser Ambrose", IsOriginal: true, Owner: &model.UserSummary{ID: owner}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, m := newCanonTestService(t)
			m.repo.EXPECT().GetByID(mock.Anything, tc.character.ID).Return(tc.character, nil)

			// when
			_, err := svc.MakeCanon(context.Background(), tc.character.ID, owner)

			// then
			require.ErrorIs(t, err, ErrNotFandomOC)
		})
	}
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
	repo.EXPECT().InStories(mock.Anything, id).Return(false, nil)

	// when
	got, err := svc.Get(context.Background(), id, owner)

	// then everything comes from the one character it asked for
	require.NoError(t, err)
	assert.True(t, got.CanEdit)
	assert.True(t, got.CanDelete)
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
	err := svc.UpdateProfile(context.Background(), character.ID, uuid.New(), dto.CharacterProfileRequest{Name: "Mira", Description: "Mine"})

	// then
	assert.ErrorIs(t, err, ErrNotOwner)
}

func TestUpdateProfile_NeedsAName(t *testing.T) {
	// given
	svc, _, _ := newTestService(t)

	// when
	err := svc.UpdateProfile(context.Background(), uuid.New(), uuid.New(), dto.CharacterProfileRequest{Name: "   ", Description: "Mine"})

	// then nothing is looked up or saved, which the strict mocks enforce
	assert.ErrorIs(t, err, category.ErrEmptyName)
}

func TestUpdateProfile_SavesToTheCharacterAMergedOneWentInto(t *testing.T) {
	// given
	svc, repo, _ := newTestService(t)
	owner := uuid.New()
	old, kept := uuid.New(), uuid.New()
	repo.EXPECT().GetByID(mock.Anything, old).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: old, MergedInto: &kept}}, nil)
	repo.EXPECT().GetByID(mock.Anything, kept).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: kept, IsOriginal: true, Owner: &model.UserSummary{ID: owner}}}, nil)
	repo.EXPECT().UpdateProfile(mock.Anything, spec.CharacterProfile{ID: kept, Name: "Mira Vale", Description: "Tidied"}).Return(nil)

	// when the writer also gives Mira her surname
	err := svc.UpdateProfile(context.Background(), old, owner, dto.CharacterProfileRequest{Name: " Mira Vale ", Description: " Tidied "})

	// then
	require.NoError(t, err)
}

type staffMocks struct {
	repo    *repository.MockCharacterRepository
	uploads *upload.MockService
	staff   *authz.MockService
	audit   *repository.MockAuditLogRepository
}

func newStaffTestService(t *testing.T) (Service, staffMocks) {
	t.Helper()

	m := staffMocks{
		repo:    repository.NewMockCharacterRepository(t),
		uploads: upload.NewMockService(t),
		staff:   authz.NewMockService(t),
		audit:   repository.NewMockAuditLogRepository(t),
	}
	categories := repository.NewMockCategoryRepository(t)
	blocks := block.NewMockService(t)
	names := category.NewService(categories, contentfilter.New(slursrule.New()), blocks)
	svc := NewService(m.repo, categories, repository.NewMockSubscriptionRepository(t), repository.NewMockWranglingRepository(t), m.audit, names, subscription.NewMockService(t), comment.NewMockService(t), m.uploads, settings.NewMockService(t), m.staff, blocks)

	return svc, m
}

func TestDelete_RemovesAnUnusedCharacterAndTheFilesItLeavesBehind(t *testing.T) {
	// given an OC with a picture and a comment with a picture
	svc, m := newStaffTestService(t)
	owner := uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Mira", IsOriginal: true, Owner: &model.UserSummary{ID: owner}}}
	m.repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.repo.EXPECT().RemoveUnused(mock.Anything, character.CharacterSummary).Return([]string{"/uploads/characters/mira.webp", "/uploads/comments/wave.png"}, nil)
	m.uploads.EXPECT().Delete([]string{"/uploads/characters/mira.webp", "/uploads/comments/wave.png"}).Return()

	// when
	err := svc.Delete(context.Background(), character.ID, owner)

	// then nothing goes in the audit log for the creator's own change, which the strict mocks enforce
	require.NoError(t, err)
}

func TestDelete_RefusesACharacterAStoryLists(t *testing.T) {
	// given
	svc, m := newStaffTestService(t)
	owner := uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Mira", IsOriginal: true, Owner: &model.UserSummary{ID: owner}}}
	m.repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.repo.EXPECT().RemoveUnused(mock.Anything, character.CharacterSummary).Return(nil, fmt.Errorf("delete character: %w", daoerr.ErrConflict))

	// when
	err := svc.Delete(context.Background(), character.ID, owner)

	// then no file is touched, which the strict mocks enforce
	assert.ErrorIs(t, err, ErrInStories)
}

func TestDelete_RefusesSomeoneWhoNeitherOwnsTheCharacterNorMayDeleteAnyone(t *testing.T) {
	// given
	svc, m := newStaffTestService(t)
	someone := uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Mira", IsOriginal: true, Owner: &model.UserSummary{ID: uuid.New()}}}
	m.repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.staff.EXPECT().Can(mock.Anything, someone, authz.PermDeleteAnyCharacter).Return(false)

	// when
	err := svc.Delete(context.Background(), character.ID, someone)

	// then
	assert.ErrorIs(t, err, ErrNotOwner)
}

func TestDelete_StaffWhoMayDeleteAnyCharacterDoSoOnTheRecord(t *testing.T) {
	// given an admin and someone else's unused OC
	svc, m := newStaffTestService(t)
	admin, creator := uuid.New(), uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Mira", IsOriginal: true, Owner: &model.UserSummary{ID: creator}}}
	m.repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.staff.EXPECT().Can(mock.Anything, admin, authz.PermDeleteAnyCharacter).Return(true)
	m.repo.EXPECT().RemoveUnused(mock.Anything, character.CharacterSummary).Return([]string{"/uploads/characters/mira.webp"}, nil)
	m.uploads.EXPECT().Delete([]string{"/uploads/characters/mira.webp"}).Return()
	m.audit.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    admin,
		Action:     audit.ActionCharacterDeleteAdmin,
		TargetType: audit.TargetCharacter,
		TargetID:   character.ID.String(),
		Details:    "name=Mira",
		SubjectID:  creator,
	}).Return(nil)

	// when
	err := svc.Delete(context.Background(), character.ID, admin)

	// then
	require.NoError(t, err)
}

func TestUpdateProfile_StaffWhoMayEditAnyCharacterRenameItOnTheRecord(t *testing.T) {
	// given an admin and someone else's OC
	svc, m := newStaffTestService(t)
	admin, creator := uuid.New(), uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Mira", IsOriginal: true, Owner: &model.UserSummary{ID: creator}}}
	m.repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.staff.EXPECT().Can(mock.Anything, admin, authz.PermEditAnyCharacter).Return(true)
	m.repo.EXPECT().UpdateProfile(mock.Anything, spec.CharacterProfile{ID: character.ID, Name: "Mira Vale"}).Return(nil)
	m.audit.EXPECT().Create(mock.Anything, audit.NewEntry{
		ActorID:    admin,
		Action:     audit.ActionCharacterUpdateAdmin,
		TargetType: audit.TargetCharacter,
		TargetID:   character.ID.String(),
		Details:    "profile, name=Mira -> Mira Vale",
		SubjectID:  creator,
	}).Return(nil)

	// when
	err := svc.UpdateProfile(context.Background(), character.ID, admin, dto.CharacterProfileRequest{Name: "Mira Vale"})

	// then
	require.NoError(t, err)
}

func TestUpdateProfile_StaffCannotEditACharacterFromTheSource(t *testing.T) {
	// given a canon character, which only wrangling changes
	svc, m := newStaffTestService(t)
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Kazuya Kujou", CategoryID: new(uuid.New())}}
	m.repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)

	// when
	err := svc.UpdateProfile(context.Background(), character.ID, uuid.New(), dto.CharacterProfileRequest{Name: "Kazuya"})

	// then no permission is even asked about, which the strict mocks enforce
	assert.ErrorIs(t, err, ErrNotOwner)
}

func TestGet_StaffWhoMayEditAndDeleteAnyCharacterSeeBothControls(t *testing.T) {
	// given an admin looking at someone else's unused OC
	svc, m := newStaffTestService(t)
	admin := uuid.New()
	character := &model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Mira", IsOriginal: true, Owner: &model.UserSummary{ID: uuid.New()}}}
	m.repo.EXPECT().GetByID(mock.Anything, character.ID).Return(character, nil)
	m.staff.EXPECT().Can(mock.Anything, admin, authz.PermEditAnyCharacter).Return(true)
	m.staff.EXPECT().Can(mock.Anything, admin, authz.PermDeleteAnyCharacter).Return(true)
	m.staff.EXPECT().Can(mock.Anything, admin, authz.PermWrangleCategories).Return(false).Maybe()
	m.repo.EXPECT().InStories(mock.Anything, character.ID).Return(false, nil)

	// when
	got, err := svc.Get(context.Background(), character.ID, admin)

	// then
	require.NoError(t, err)
	assert.True(t, got.CanEdit)
	assert.True(t, got.CanDelete)
}

func TestPairings_ShowsWhichOfACharactersPairingsYouFollow(t *testing.T) {
	// given Kazuya is romantically paired with Victorique, which you follow, platonically with her too, and with Avril, which nobody has followed yet
	svc, repo, _, followed := newTestServiceWithSubscriptions(t)
	me, kazuya, victorique, avril, romanceID, friendshipID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	reader := spec.Reader{ID: me, Languages: []string{"ja"}}
	page := bounds.NewPage(0, 0)
	listing := spec.CharacterPairingPage{CharacterID: kazuya, Reader: reader, Limit: page.Limit(), Offset: page.Offset()}
	repo.EXPECT().ListPairings(mock.Anything, listing).Return([]model.CharacterPairing{
		{PartnerID: victorique, PartnerName: "Victorique de Blois", Kind: model.PairingRomantic, StoryCount: 3, HiddenCount: 4},
		{PartnerID: victorique, PartnerName: "Victorique de Blois", Kind: model.PairingPlatonic, StoryCount: 2},
		{PartnerID: avril, PartnerName: "Avril Bradley", Kind: model.PairingRomantic, StoryCount: 1},
	}, nil)
	repo.EXPECT().CountPairings(mock.Anything, listing).Return(3, nil)
	romance := spec.NewPairing(kazuya, victorique, model.PairingRomantic)
	friendship := spec.NewPairing(kazuya, victorique, model.PairingPlatonic)
	repo.EXPECT().ListPairingsFor(mock.Anything, []spec.Pairing{romance, friendship, spec.NewPairing(kazuya, avril, model.PairingRomantic)}).Return([]model.Pairing{
		{ID: romanceID, Kind: model.PairingRomantic, First: model.PairingMember{CharacterID: romance.FirstCharacterID}, Second: model.PairingMember{CharacterID: romance.SecondCharacterID}},
		{ID: friendshipID, Kind: model.PairingPlatonic, First: model.PairingMember{CharacterID: friendship.FirstCharacterID}, Second: model.PairingMember{CharacterID: friendship.SecondCharacterID}},
	}, nil)
	followed.EXPECT().ListSubscribedTargets(mock.Anything, spec.SubscriptionLookup{UserID: me, Kind: spec.SubscriptionPairing, TargetIDs: []uuid.UUID{romanceID, friendshipID}}).Return([]uuid.UUID{romanceID}, nil)

	// when
	got, err := svc.Pairings(context.Background(), reader, kazuya, "", page)

	// then following the romance does not count as following the friendship
	require.NoError(t, err)
	assert.Equal(t, 3, got.Total)
	assert.Equal(t, []dto.CharacterPairingResponse{
		{PartnerID: victorique, PartnerName: "Victorique de Blois", Kind: "romantic", StoryCount: 3, HiddenCount: 4, PairingID: &romanceID, Following: true},
		{PartnerID: victorique, PartnerName: "Victorique de Blois", Kind: "platonic", StoryCount: 2, PairingID: &friendshipID},
		{PartnerID: avril, PartnerName: "Avril Bradley", Kind: "romantic", StoryCount: 1},
	}, got.Pairings)
}
