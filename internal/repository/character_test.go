package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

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

func characterKey(character model.CharacterRow) cache.Key {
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
	s := spec.NewCharacter{CategoryID: fandom, Name: "Victorique de Blois"}
	characterDAO.EXPECT().Create(mock.Anything, s).Return(created, nil)
	expectDel(t, client, castKey(fandom))

	// when
	id, err := NewCharacterRepo(nil, characterDAO, c).Create(context.Background(), s)

	// then
	require.NoError(t, err)
	assert.Equal(t, created, id)
}

func TestCharacterRepository_ACrossoverListsBothFandomsInOneQueryWithoutTheCache(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	fandoms := []uuid.UUID{uuid.New(), uuid.New()}
	cast := []model.CharacterRow{{ID: uuid.New(), CategoryID: fandoms[1], Name: "Avril Bradley"}, {ID: uuid.New(), CategoryID: fandoms[0], Name: "Kazuya Kujou"}}
	characterDAO.EXPECT().ListByCategories(mock.Anything, fandoms).Return(cast, nil).Once()
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

	// when
	got, err := NewCharacterRepo(nil, characterDAO, c).ListByCategories(context.Background(), fandoms)

	// then
	require.NoError(t, err)
	assert.Equal(t, cast, got)
}

func TestCharacterRepository_MovingACharacterInvalidatesItAndBothFandomsLists(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	moving := model.CharacterRow{ID: uuid.New(), CategoryID: uuid.New()}
	s := spec.CharacterMove{ID: moving.ID, CategoryID: uuid.New()}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{moving.ID}).Return([]model.CharacterRow{moving}, nil)
	characterDAO.EXPECT().Move(mock.Anything, s).Return(true, nil)
	expectDel(t, client, characterKey(moving), castKey(moving.CategoryID), castKey(s.CategoryID))

	// when
	moved, err := NewCharacterRepo(nil, characterDAO, c).Move(context.Background(), s)

	// then
	require.NoError(t, err)
	assert.True(t, moved)
}

func TestCharacterRepository_MarkingAMergeInvalidatesBothAndEveryoneAlreadyMergedIntoIt(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	fandom := uuid.New()
	source := model.CharacterRow{ID: uuid.New(), CategoryID: fandom}
	target := model.CharacterRow{ID: uuid.New(), CategoryID: fandom}
	earlier := model.CharacterRow{ID: uuid.New(), CategoryID: fandom}
	s := spec.CharacterMerge{SourceID: source.ID, TargetID: target.ID}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{source.ID, target.ID}).Return([]model.CharacterRow{source, target}, nil)
	characterDAO.EXPECT().ListMergedInto(mock.Anything, source.ID).Return([]model.CharacterRow{earlier}, nil)
	characterDAO.EXPECT().MarkMerged(mock.Anything, s).Return(nil)
	expectDel(t, client, characterKey(source), castKey(fandom), characterKey(target), castKey(fandom), characterKey(earlier), castKey(fandom))

	// when
	err := NewCharacterRepo(nil, characterDAO, c).MarkMerged(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_MovingAFandomsCharactersInvalidatesThemAndBothLists(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	s := spec.CategoryMerge{SourceID: uuid.New(), TargetID: uuid.New()}
	moving := model.CharacterRow{ID: uuid.New(), CategoryID: s.SourceID}
	characterDAO.EXPECT().ListByCategories(mock.Anything, []uuid.UUID{s.SourceID}).Return([]model.CharacterRow{moving}, nil)
	characterDAO.EXPECT().MoveAllToCategory(mock.Anything, s).Return(nil)
	expectDel(t, client, characterKey(moving), castKey(s.SourceID), castKey(s.SourceID), castKey(s.TargetID))

	// when
	err := NewCharacterRepo(nil, characterDAO, c).MoveAllToCategory(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_AFailedRenameInvalidatesNothing(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	tx := &sql.Tx{}
	renaming := model.CharacterRow{ID: uuid.New(), CategoryID: uuid.New()}
	s := spec.CharacterRename{ID: renaming.ID, Name: "Victorique"}
	characterDAO.EXPECT().GetByID(mock.Anything, renaming.ID, []*sql.Tx{tx}).Return(&renaming, nil)
	characterDAO.EXPECT().UpdateName(mock.Anything, s, []*sql.Tx{tx}).Return(false, errors.New("db down"))
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

	// when
	err := NewCharacterRepo(nil, characterDAO, c).Rename(context.Background(), s, tx)

	// then
	require.Error(t, err)
}

func TestWranglingRepository_MergingACharacterChangesEachDomainOnlyThroughItsRepository(t *testing.T) {
	// given
	characters := NewMockCharacterRepository(t)
	fanfics := NewMockFanficRepository(t)
	subscriptions := NewMockSubscriptionRepository(t)
	tx := &sql.Tx{}
	source := model.CharacterRow{ID: uuid.New(), Name: "Victorica"}
	s := spec.CharacterMerge{SourceID: source.ID, TargetID: uuid.New()}
	characters.EXPECT().GetByID(mock.Anything, source.ID, []*sql.Tx{tx}).Return(&source, nil)
	fanfics.EXPECT().RepointCharacters(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	fanfics.EXPECT().DeleteCharactersFor(mock.Anything, source.ID, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().MoveAliases(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().AddAlias(mock.Anything, s.TargetID, "Victorica", []*sql.Tx{tx}).Return(nil)
	subscriptions.EXPECT().MoveCharacterFollows(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	subscriptions.EXPECT().DeleteCharacterFollows(mock.Anything, source.ID, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().AddMergedPairings(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	subscriptions.EXPECT().MovePairingFollows(mock.Anything, s, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().DeletePairingsFor(mock.Anything, source.ID, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().MarkMerged(mock.Anything, s, []*sql.Tx{tx}).Return(nil)

	// when
	err := NewWranglingRepo(nil, nil, characters, fanfics, subscriptions).MergeCharacter(context.Background(), s, tx)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_EditingAProfileInvalidatesTheCharacterAndItsFandomsList(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	editing := model.CharacterRow{ID: uuid.New(), CategoryID: uuid.New()}
	s := spec.CharacterProfile{ID: editing.ID, Description: "A grey wolf"}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{editing.ID}).Return([]model.CharacterRow{editing}, nil)
	characterDAO.EXPECT().UpdateProfile(mock.Anything, s).Return(nil)
	expectDel(t, client, characterKey(editing), castKey(editing.CategoryID))

	// when
	err := NewCharacterRepo(nil, characterDAO, c).UpdateProfile(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_SavingFetchedDetailsInvalidatesTheCharacterAndItsFandomsList(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	detailing := model.CharacterRow{ID: uuid.New(), CategoryID: uuid.New()}
	s := spec.ExternalCharacterDetailsSave{CharacterID: detailing.ID, Description: "A grey wolf"}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{detailing.ID}).Return([]model.CharacterRow{detailing}, nil)
	characterDAO.EXPECT().SaveListedDetails(mock.Anything, s).Return(nil)
	expectDel(t, client, characterKey(detailing), castKey(detailing.CategoryID))

	// when
	err := NewCharacterRepo(nil, characterDAO, c).SaveListedDetails(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestCharacterRepository_InsertingOutsideCharactersInvalidatesThoseWrittenAndTheFandomsList(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	fandom := uuid.New()
	written := model.CharacterRow{ID: uuid.New(), CategoryID: fandom}
	s := spec.ExternalChain{CategoryID: fandom}
	characterDAO.EXPECT().InsertListed(mock.Anything, s).Return([]uuid.UUID{written.ID}, nil)
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{written.ID}).Return([]model.CharacterRow{written}, nil)
	expectDel(t, client, characterKey(written), castKey(fandom), castKey(fandom))

	// when
	ids, err := NewCharacterRepo(nil, characterDAO, c).InsertListed(context.Background(), s)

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
	tx := &sql.Tx{}
	target := uuid.New()
	merged := uuid.New()
	merge := spec.CategoryMerge{SourceID: merged, TargetID: target}
	s := spec.FranchiseLink{Chain: spec.ExternalChain{CategoryID: target}, MergeIDs: []uuid.UUID{merged}}
	wrangling.EXPECT().MergeCategory(mock.Anything, merge, []*sql.Tx{tx}).Return(nil)
	listed.EXPECT().RepointTitles(mock.Anything, merge, []*sql.Tx{tx}).Return(nil)
	listed.EXPECT().LinkTitles(mock.Anything, spec.ExternalLink{Chain: s.Chain}, []*sql.Tx{tx}).Return(nil)
	categories.EXPECT().AddListedAliases(mock.Anything, spec.ExternalAliases{CategoryID: target}, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().InsertListed(mock.Anything, s.Chain, []*sql.Tx{tx}).Return(nil, nil)
	listed.EXPECT().MapCharacters(mock.Anything, s.Chain, []*sql.Tx{tx}).Return(nil)
	characters.EXPECT().ReviewListed(mock.Anything, s.Chain.Titles, []*sql.Tx{tx}).Return(nil, nil)
	characters.EXPECT().AddListedAliases(mock.Anything, s.Chain.Titles, []*sql.Tx{tx}).Return(nil)
	pending.EXPECT().AttachIn(mock.Anything, target, []*sql.Tx{tx}).Return(0, nil)
	listed.EXPECT().ListWaiters(mock.Anything, s.Chain.Titles, []*sql.Tx{tx}).Return(nil, nil)
	repo := NewListedRepo(nil, listed, nil, categories, characters, wrangling, pending)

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
	err := NewListedRepo(nil, listed, nil, nil, characters, nil, nil).StoreCharacterDetails(context.Background(), s)

	// then
	require.NoError(t, err)
}

func TestUserRepository_DeletingAnAccountInvalidatesEveryCharacterThatGoesWithIt(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	characters := NewMockCharacterRepository(t)
	userDAO := dao.NewMockUserDAO(t)
	userID := uuid.New()
	original := model.CharacterRow{ID: uuid.New(), CategoryID: uuid.New()}
	universe := uuid.New()
	categories := NewMockCategoryRepository(t)
	characters.EXPECT().ListOfUser(mock.Anything, userID).Return([]model.CharacterRow{original}, nil)
	categories.EXPECT().ListUniversesByOwner(mock.Anything, userID).Return([]model.FanficCategoryRow{{ID: universe}}, nil)
	userDAO.EXPECT().DeleteAccount(mock.Anything, userID).Return(nil)
	expectDel(t, client, cache.UserRole.Key(userID.String()), cache.UserBlockedIDs.Key(userID.String()))
	expectDel(t, client, characterKey(original), castKey(original.CategoryID))
	expectDel(t, client, cache.Category.Key(universe.String()), cache.CategoryAliases.Key(universe.String()))
	repo := NewUserRepo(nil, userDAO, c, nil, nil, nil, nil, nil, nil, nil, characters, categories)

	// when
	err := repo.DeleteAccount(context.Background(), userID)

	// then
	require.NoError(t, err)
}
