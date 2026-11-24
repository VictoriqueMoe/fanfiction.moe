package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	valkeymock "github.com/valkey-io/valkey-go/mock"
	"go.uber.org/mock/gomock"
)

func newValkeyCache(t *testing.T) (*cache.Manager, *valkeymock.Client) {
	t.Helper()

	client := valkeymock.NewClient(gomock.NewController(t))

	return cache.NewManager(engines.NewValkeyWithClient(client)), client
}

func characterKey(character model.CharacterSummary) cache.Key {
	return cache.Character.Key(character.ID.String())
}

func castKey(categoryID uuid.UUID) cache.Key {
	return cache.CharacterCast.Key(categoryID.String())
}

func TestCharacterRepository_CreatingACharacterInvalidatesItsFandomsCharacterList(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	fandom := uuid.New()
	created := uuid.New()
	s := spec.NewCharacter{CategoryID: &fandom, Name: "Victorique de Blois"}
	characterDAO.EXPECT().Create(mock.Anything, s).Return(created, nil)
	expectDel(t, client, castKey(fandom))

	// when
	id, err := NewCharacterRepo(nil, characterDAO, c, nil, nil).Create(context.Background(), s)

	// then
	require.NoError(t, err)
	assert.Equal(t, created, id)
}

func TestCharacterRepository_ACrossoverListsBothFandomsInOneQueryWithoutTheCache(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	fandoms := []uuid.UUID{uuid.New(), uuid.New()}
	cast := []model.CharacterSummary{{ID: uuid.New(), CategoryID: &fandoms[1], Name: "Avril Bradley"}, {ID: uuid.New(), CategoryID: &fandoms[0], Name: "Kazuya Kujou"}}
	characterDAO.EXPECT().ListByCategories(mock.Anything, fandoms).Return(cast, nil).Once()
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

	// when
	got, err := NewCharacterRepo(nil, characterDAO, c, nil, nil).ListByCategories(context.Background(), fandoms)

	// then
	require.NoError(t, err)
	assert.Equal(t, cast, got)
}

func TestCharacterRepository_MovingACharacterInvalidatesItAndBothFandomsLists(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	moving := model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New())}
	s := spec.CharacterMove{ID: moving.ID, CategoryID: uuid.New()}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{moving.ID}).Return([]model.CharacterSummary{moving}, nil)
	characterDAO.EXPECT().Move(mock.Anything, s).Return(true, nil)
	expectDel(t, client, characterKey(moving), castKey(*moving.CategoryID), castKey(s.CategoryID))

	// when
	moved, err := NewCharacterRepo(nil, characterDAO, c, nil, nil).Move(context.Background(), s)

	// then
	require.NoError(t, err)
	assert.True(t, moved)
}

func TestCharacterRepository_MarkingAMergeInvalidatesBothAndEveryoneAlreadyMergedIntoIt(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	fandom := uuid.New()
	source := model.CharacterSummary{ID: uuid.New(), CategoryID: &fandom}
	target := model.CharacterSummary{ID: uuid.New(), CategoryID: &fandom}
	earlier := model.CharacterSummary{ID: uuid.New(), CategoryID: &fandom}
	s := spec.CharacterMerge{SourceID: source.ID, TargetID: target.ID}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{source.ID, target.ID}).Return([]model.CharacterSummary{source, target}, nil)
	characterDAO.EXPECT().ListMergedInto(mock.Anything, source.ID).Return([]model.CharacterSummary{earlier}, nil)
	characterDAO.EXPECT().MarkMerged(mock.Anything, s).Return(nil)
	expectDel(t, client, characterKey(source), castKey(fandom), characterKey(target), castKey(fandom), characterKey(earlier), castKey(fandom))

	// when
	err := NewCharacterRepo(nil, characterDAO, c, nil, nil).MarkMerged(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_MovingAFandomsCharactersInvalidatesThemAndBothLists(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	s := spec.CategoryMerge{SourceID: uuid.New(), TargetID: uuid.New()}
	moving := model.CharacterSummary{ID: uuid.New(), CategoryID: &s.SourceID}
	characterDAO.EXPECT().ListByCategories(mock.Anything, []uuid.UUID{s.SourceID}).Return([]model.CharacterSummary{moving}, nil)
	characterDAO.EXPECT().MoveAllToCategory(mock.Anything, s).Return(nil)
	expectDel(t, client, characterKey(moving), castKey(s.SourceID), castKey(s.SourceID), castKey(s.TargetID))

	// when
	err := NewCharacterRepo(nil, characterDAO, c, nil, nil).MoveAllToCategory(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_AFailedRenameInvalidatesNothing(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	tx := &sql.Tx{}
	renaming := model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New())}}
	s := spec.CharacterRename{ID: renaming.ID, Name: "Victorique"}
	characterDAO.EXPECT().GetByID(mock.Anything, renaming.ID, []*sql.Tx{tx}).Return(&renaming, nil)
	characterDAO.EXPECT().ListRelatedTo(mock.Anything, []uuid.UUID{renaming.ID}, []*sql.Tx{tx}).Return(nil, nil)
	characterDAO.EXPECT().UpdateName(mock.Anything, s, []*sql.Tx{tx}).Return(false, errors.New("db down"))
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

	// when
	err := NewCharacterRepo(nil, characterDAO, c, nil, nil).Rename(context.Background(), s, tx)

	// then
	require.Error(t, err)
}

func TestCharacterRepository_EveryWriteToAFullCharacterInvalidatesEveryoneWhoShowsIt(t *testing.T) {
	id, other, third := uuid.New(), uuid.New(), uuid.New()
	ctx := context.Background()
	titles := []model.ExternalRef{{Kind: model.ExternalKindAnime, ExternalID: "1"}}
	byID := func(ids ...uuid.UUID) []cache.Key {
		keys := make([]cache.Key, 0, len(ids))
		for _, key := range ids {
			keys = append(keys, cache.Character.Key(key.String()))
		}

		return keys
	}

	tests := []struct {
		name  string
		given func(d *dao.MockCharacterDAO)
		write func(r CharacterRepository) error
		want  []cache.Key
	}{
		{
			name:  "adding an alias",
			given: func(d *dao.MockCharacterDAO) { d.EXPECT().AddAlias(mock.Anything, id, "Vic").Return(nil) },
			write: func(r CharacterRepository) error { return r.AddAlias(ctx, id, "Vic") },
			want:  byID(id),
		},
		{
			name: "moving aliases changes the character that receives them",
			given: func(d *dao.MockCharacterDAO) {
				d.EXPECT().MoveAliases(mock.Anything, spec.CharacterMerge{SourceID: id, TargetID: other}).Return(nil)
			},
			write: func(r CharacterRepository) error {
				return r.MoveAliases(ctx, spec.CharacterMerge{SourceID: id, TargetID: other})
			},
			want: byID(other),
		},
		{
			name: "listed aliases change only the characters that gained one",
			given: func(d *dao.MockCharacterDAO) {
				d.EXPECT().AddListedAliases(mock.Anything, titles).Return([]uuid.UUID{id, other}, nil)
			},
			write: func(r CharacterRepository) error {
				_, err := r.AddListedAliases(ctx, titles)
				return err
			},
			want: byID(id, other),
		},
		{
			name: "a new relationship shows on both characters",
			given: func(d *dao.MockCharacterDAO) {
				d.EXPECT().AddRelationship(mock.Anything, id, spec.CharacterRelationship{RelatedID: other, Label: "sister of"}).Return(nil)
			},
			write: func(r CharacterRepository) error {
				return r.AddRelationship(ctx, id, spec.CharacterRelationship{RelatedID: other, Label: "sister of"})
			},
			want: byID(id, other),
		},
		{
			name: "clearing relationships changes everyone they pointed at",
			given: func(d *dao.MockCharacterDAO) {
				d.EXPECT().DeleteRelationships(mock.Anything, id).Return([]uuid.UUID{other, third}, nil)
			},
			write: func(r CharacterRepository) error {
				_, err := r.DeleteRelationships(ctx, id)
				return err
			},
			want: byID(other, third, id),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			c, client := newValkeyCache(t)
			characterDAO := dao.NewMockCharacterDAO(t)
			tt.given(characterDAO)
			expectDel(t, client, tt.want...)

			// when
			err := tt.write(NewCharacterRepo(nil, characterDAO, c, nil, nil))

			// then
			require.NoError(t, err)
		})
	}
}

func TestCharacterRepository_DeletingACharacterInvalidatesEveryoneRelatedToIt(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	deleting := model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New())}
	related := uuid.New()
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{deleting.ID}).Return([]model.CharacterSummary{deleting}, nil)
	characterDAO.EXPECT().ListRelatedTo(mock.Anything, []uuid.UUID{deleting.ID}).Return([]uuid.UUID{related}, nil)
	characterDAO.EXPECT().Delete(mock.Anything, deleting.ID).Return(nil)
	expectDel(t, client, characterKey(deleting), castKey(*deleting.CategoryID))
	expectDel(t, client, cache.Character.Key(related.String()))

	// when
	err := NewCharacterRepo(nil, characterDAO, c, nil, nil).Delete(context.Background(), deleting.ID)

	// then
	require.NoError(t, err)
}

func TestWranglingRepository_MergingACharacterChangesEachDomainOnlyThroughItsRepository(t *testing.T) {
	// given
	characters := NewMockCharacterRepository(t)
	fanfics := NewMockFanficRepository(t)
	subscriptions := NewMockSubscriptionRepository(t)
	tx := &sql.Tx{}
	source := model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Victorica"}}
	target := model.Character{CharacterSummary: model.CharacterSummary{ID: uuid.New(), Name: "Victorique de Blois"}}
	s := spec.CharacterMerge{SourceID: source.ID, TargetID: target.ID}
	characters.EXPECT().GetByID(mock.Anything, source.ID, []*sql.Tx{tx}).Return(&source, nil)
	characters.EXPECT().GetByID(mock.Anything, target.ID, []*sql.Tx{tx}).Return(&target, nil)
	fanfics.EXPECT().RepointCharacters(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	fanfics.EXPECT().DeleteCharactersFor(mock.Anything, source.ID, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().MoveAliases(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().AddAlias(mock.Anything, s.TargetID, "Victorica", []*sql.Tx{tx}).Return(nil)
	subscriptions.EXPECT().MoveCharacterSubscriptions(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	subscriptions.EXPECT().DeleteCharacterSubscriptions(mock.Anything, source.ID, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().AddMergedPairings(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	subscriptions.EXPECT().MovePairingSubscriptions(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().DeletePairingsFor(mock.Anything, source.ID, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().MarkMerged(mock.Anything, s, []*sql.Tx{tx}).Return(nil)

	// when
	err := NewWranglingRepo(nil, nil, characters, fanfics, subscriptions).MergeCharacter(context.Background(), s, tx)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_EditingAProfileInvalidatesTheCharacterItsFandomsListAndWhoItIsRelatedTo(t *testing.T) {
	// given a character whose name shows on its sister's profile
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	editing := model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New())}
	sister := model.CharacterSummary{ID: uuid.New()}
	s := spec.CharacterProfile{ID: editing.ID, Name: "Juno Vale", Description: "A grey wolf"}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{editing.ID}).Return([]model.CharacterSummary{editing}, nil)
	characterDAO.EXPECT().ListRelatedTo(mock.Anything, []uuid.UUID{editing.ID}).Return([]uuid.UUID{sister.ID}, nil)
	characterDAO.EXPECT().UpdateProfile(mock.Anything, s).Return(nil)
	expectDel(t, client, characterKey(editing), castKey(*editing.CategoryID))
	expectDel(t, client, characterKey(sister))

	// when
	err := NewCharacterRepo(nil, characterDAO, c, nil, nil).UpdateProfile(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_SavingFetchedDetailsInvalidatesTheCharacterAndItsFandomsList(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	detailing := model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New())}
	s := spec.ExternalCharacterDetailsSave{CharacterID: detailing.ID, Description: "A grey wolf"}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{detailing.ID}).Return([]model.CharacterSummary{detailing}, nil)
	characterDAO.EXPECT().SaveListedDetails(mock.Anything, s).Return(nil)
	expectDel(t, client, characterKey(detailing), castKey(*detailing.CategoryID))

	// when
	err := NewCharacterRepo(nil, characterDAO, c, nil, nil).SaveListedDetails(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_InsertingOutsideCharactersInvalidatesThoseWrittenAndTheFandomsList(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	fandom := uuid.New()
	written := model.CharacterSummary{ID: uuid.New(), CategoryID: &fandom}
	s := spec.ExternalChain{CategoryID: fandom}
	characterDAO.EXPECT().InsertListed(mock.Anything, s).Return([]uuid.UUID{written.ID}, nil)
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{written.ID}).Return([]model.CharacterSummary{written}, nil)
	expectDel(t, client, characterKey(written), castKey(fandom), castKey(fandom))

	// when
	ids, err := NewCharacterRepo(nil, characterDAO, c, nil, nil).InsertListed(context.Background(), s)

	// then
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{written.ID}, ids)
}

func TestListedRepository_LinkingAFranchiseWritesCharactersAndFandomsOnlyThroughTheirOwnRepositories(t *testing.T) {
	// given
	listed := dao.NewMockListedDAO(t)
	categories := NewMockCategoryRepository(t)
	characters := NewMockCharacterRepository(t)
	wrangling := NewMockWranglingRepository(t)
	pending := NewMockPendingCharacterRepository(t)
	fanfics := NewMockFanficRepository(t)
	tx := &sql.Tx{}
	target := uuid.New()
	merged := uuid.New()
	merge := spec.CategoryMerge{SourceID: merged, TargetID: target}
	s := spec.FranchiseLink{Chain: spec.ExternalChain{CategoryID: target}, MergeIDs: []uuid.UUID{merged}}
	merging := []uuid.UUID{target, merged}
	fanfics.EXPECT().LockCounts(mock.Anything, spec.CountLocks{IDs: merging, FiledIn: merging}, []*sql.Tx{tx}).Return(nil)
	wrangling.EXPECT().MergeCategory(mock.Anything, merge, []*sql.Tx{tx}).Return(nil)
	listed.EXPECT().RepointTitles(mock.Anything, merge, []*sql.Tx{tx}).Return(nil)
	listed.EXPECT().LinkTitles(mock.Anything, spec.ExternalLink{Chain: s.Chain}, []*sql.Tx{tx}).Return(nil)
	categories.EXPECT().AddListedAliases(mock.Anything, spec.ExternalAliases{CategoryID: target}, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().InsertListed(mock.Anything, s.Chain, []*sql.Tx{tx}).Return(nil, nil)
	listed.EXPECT().MapCharacters(mock.Anything, s.Chain, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().ReviewListed(mock.Anything, s.Chain.Titles, []*sql.Tx{tx}).Return(nil, nil)
	characters.EXPECT().AddListedAliases(mock.Anything, s.Chain.Titles, []*sql.Tx{tx}).Return(nil, nil)
	pending.EXPECT().AttachIn(mock.Anything, target, []*sql.Tx{tx}).Return(0, nil)
	listed.EXPECT().ListWaiters(mock.Anything, s.Chain.Titles, []*sql.Tx{tx}).Return(nil, nil)
	repo := NewListedRepo(nil, listed, nil, categories, characters, fanfics, wrangling, pending)

	// when
	_, err := repo.LinkFranchise(context.Background(), s, tx)

	// then
	require.NoError(t, err)
}

func TestListedRepository_StoringDetailsSavesThemOutsideATransactionSoTheCacheIsClearedAfterTheyAreCommitted(t *testing.T) {
	// given
	listed := dao.NewMockListedDAO(t)
	characters := NewMockCharacterRepository(t)
	s := spec.ExternalCharacterDetailsSave{CharacterID: uuid.New(), Description: "A witch."}
	characters.EXPECT().SaveListedDetails(mock.Anything, s).Return(nil)
	listed.EXPECT().MarkCharacterDetailsFetched(mock.Anything, s.CharacterID).Return(nil)

	// when
	err := NewListedRepo(nil, listed, nil, nil, characters, nil, nil, nil).StoreCharacterDetails(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestUserRepository_RemovingAnAccountInvalidatesEveryCharacterThatGoesWithIt(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	userID := uuid.New()
	original := model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New())}
	someoneElses := uuid.New()
	universe := uuid.New()
	expectDel(t, client, cache.UserRole.Key(userID.String()), cache.UserBlockedIDs.Key(userID.String()), cache.User.Key(userID.String()))
	expectDel(t, client, characterKey(original), castKey(*original.CategoryID))
	expectDel(t, client, cache.Character.Key(someoneElses.String()))
	expectDel(t, client, cache.Category.Key(universe.String()))
	repo := &userRepository{cache: c}

	// when
	repo.invalidateAfterUserDelete(context.Background(), userID, []model.CharacterSummary{original}, []uuid.UUID{someoneElses}, []model.FanficCategory{{ID: universe}}, nil)

	// then the expected deletes are checked by the cache client mock
}

func TestUserRepository_RemovingAnAccountDeletesTheirUniversesBeforeTheAccountInOneTransaction(t *testing.T) {
	// given a caller-supplied transaction, so the repo joins it instead of opening one
	c, client := newValkeyCache(t)
	characters := NewMockCharacterRepository(t)
	categories := NewMockCategoryRepository(t)
	auditLogs := NewMockAuditLogRepository(t)
	fanfics := NewMockFanficRepository(t)
	userDAO := dao.NewMockUserDAO(t)
	userID := uuid.New()
	story := uuid.New()
	universe := uuid.New()
	tx := new(sql.Tx)
	entry := audit.NewEntry{ActorID: userID, Action: audit.ActionDeleteAccount, TargetType: audit.TargetUser, TargetID: userID.String()}
	joined := []*sql.Tx{tx}
	locks := spec.CountLocks{IDs: []uuid.UUID{universe}, StoryIDs: []uuid.UUID{story}, FiledIn: []uuid.UUID{universe}, Scopes: []string{model.NoFandomScope}, FollowedBy: userID, ReactedBy: userID}
	mock.InOrder(
		characters.EXPECT().ListOfUser(mock.Anything, userID, joined).Return(nil, nil).Call,
		characters.EXPECT().ListRelatedTo(mock.Anything, []uuid.UUID{}, joined).Return(nil, nil).Call,
		categories.EXPECT().ListUniversesByOwner(mock.Anything, spec.UniversesOfOwner{OwnerID: userID, IncludeDeleted: true}, joined).Return([]model.FanficCategory{{ID: universe}}, nil).Call,
		fanfics.EXPECT().ListIDsByAuthor(mock.Anything, userID, joined).Return([]uuid.UUID{story}, nil).Call,
		fanfics.EXPECT().LockCounts(mock.Anything, locks, joined).Return(nil).Call,
		auditLogs.EXPECT().Create(mock.Anything, entry, joined).Return(nil).Call,
		categories.EXPECT().DeleteUniversesOfOwner(mock.Anything, userID, joined).Return(nil).Call,
		userDAO.EXPECT().DeleteAccount(mock.Anything, userID, joined).Return(nil).Call,
	)
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)
	repo := NewUserRepo(nil, userDAO, c, nil, auditLogs, nil, nil, nil, nil, nil, characters, categories, fanfics)

	// when
	err := repo.RemoveAccount(context.Background(), spec.AccountDeletion{UserID: userID, Audit: entry}, tx)

	// then everything the deletion recounts is locked first, the universes go before the account, so no cascade can update a fandom whose universe is already gone, and nothing is cleared while the transaction is open
	require.NoError(t, err)
}
