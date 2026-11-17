package repository

import (
	"context"
	"database/sql"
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
	"go.uber.org/mock/gomock"
)

const (
	testCacheBytes = 1 << 20
)

func newMemoryCache() *cache.Manager {
	return cache.NewManager(engines.NewInMemory(testCacheBytes))
}

func categoryKeys(ids ...uuid.UUID) []cache.Key {
	keys := make([]cache.Key, 0, len(ids))
	for _, id := range ids {
		keys = append(keys, cache.Category.Key(id.String()))
	}

	return keys
}

func TestCategoryRepository_ReadsAFandomOnceUntilItIsWritten(t *testing.T) {
	// given
	ctx := context.Background()
	categoryDAO := dao.NewMockCategoryDAO(t)
	id := uuid.New()
	categoryDAO.EXPECT().GetByID(mock.Anything, id).Return(&model.Category{ID: id, Name: "Gosick", Status: "unreviewed"}, nil).Once()
	repo := NewCategoryRepo(nil, categoryDAO, newMemoryCache())

	// when
	first, firstErr := repo.GetByID(ctx, id)
	second, secondErr := repo.GetByID(ctx, id)

	categoryDAO.EXPECT().ApproveMedia(mock.Anything, id).Return(true, nil)
	_, approveErr := repo.ApproveMedia(ctx, id)

	categoryDAO.EXPECT().GetByID(mock.Anything, id).Return(&model.Category{ID: id, Name: "Gosick", Status: "reviewed"}, nil).Once()
	third, thirdErr := repo.GetByID(ctx, id)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	require.NoError(t, approveErr)
	require.NoError(t, thirdErr)
	assert.Equal(t, first, second)
	assert.Equal(t, "reviewed", third.Status)
}

func TestCategoryRepository_InsideATransactionReadsTheDatabase(t *testing.T) {
	// given
	categoryDAO := dao.NewMockCategoryDAO(t)
	tx := &sql.Tx{}
	id := uuid.New()
	categoryDAO.EXPECT().GetByID(mock.Anything, id, []*sql.Tx{tx}).Return(&model.Category{ID: id}, nil).Twice()
	repo := NewCategoryRepo(nil, categoryDAO, newMemoryCache())

	// when
	_, firstErr := repo.GetByID(context.Background(), id, tx)
	_, secondErr := repo.GetByID(context.Background(), id, tx)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
}

func TestCategoryRepository_CachesAFandomWithItsAliases(t *testing.T) {
	// given
	ctx := context.Background()
	categoryDAO := dao.NewMockCategoryDAO(t)
	id := uuid.New()
	categoryDAO.EXPECT().GetByID(mock.Anything, id).Return(&model.Category{ID: id, Aliases: []string{"ゴシック"}}, nil).Once()
	repo := NewCategoryRepo(nil, categoryDAO, newMemoryCache())

	// when
	first, firstErr := repo.GetByID(ctx, id)
	second, secondErr := repo.GetByID(ctx, id)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, []string{"ゴシック"}, first.Aliases)
	assert.Equal(t, []string{"ゴシック"}, second.Aliases)
}

func TestCategoryRepository_ReadsTheAliasesOfSeveralFandomsInOneQuery(t *testing.T) {
	// given
	c, client := newValkeyCache(t)
	categoryDAO := dao.NewMockCategoryDAO(t)
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	categoryDAO.EXPECT().Aliases(mock.Anything, ids).Return(map[uuid.UUID][]string{}, nil).Once()
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

	// when
	_, err := NewCategoryRepo(nil, categoryDAO, c).Aliases(context.Background(), ids)

	// then
	require.NoError(t, err)
}

func TestCategoryRepository_EveryWriteInvalidatesTheFandomsItChanges(t *testing.T) {
	id, target, earlier := uuid.New(), uuid.New(), uuid.New()
	ctx := context.Background()

	tests := []struct {
		name  string
		given func(d *dao.MockCategoryDAO)
		write func(r CategoryRepository) error
		want  []cache.Key
	}{
		{
			name: "adding listed aliases",
			given: func(d *dao.MockCategoryDAO) {
				d.EXPECT().AddListedAliases(mock.Anything, spec.ExternalAliases{CategoryID: id}).Return(nil)
			},
			write: func(r CategoryRepository) error { return r.AddListedAliases(ctx, spec.ExternalAliases{CategoryID: id}) },
			want:  categoryKeys(id),
		},
		{
			name: "editing a universe",
			given: func(d *dao.MockCategoryDAO) {
				d.EXPECT().UpdateUniverseDetails(mock.Anything, spec.UniverseDetails{CategoryID: id}).Return(nil)
			},
			write: func(r CategoryRepository) error {
				return r.UpdateUniverseDetails(ctx, spec.UniverseDetails{CategoryID: id})
			},
			want: categoryKeys(id),
		},
		{
			name: "renaming a universe",
			given: func(d *dao.MockCategoryDAO) {
				d.EXPECT().RenameUniverse(mock.Anything, spec.UniverseDetails{CategoryID: id}).Return(nil)
			},
			write: func(r CategoryRepository) error { return r.RenameUniverse(ctx, spec.UniverseDetails{CategoryID: id}) },
			want:  categoryKeys(id),
		},
		{
			name:  "adding an alias",
			given: func(d *dao.MockCategoryDAO) { d.EXPECT().AddAlias(mock.Anything, id, "Gosick").Return(nil) },
			write: func(r CategoryRepository) error { return r.AddAlias(ctx, id, "Gosick") },
			want:  categoryKeys(id),
		},
		{
			name: "moving aliases changes the fandom that receives them",
			given: func(d *dao.MockCategoryDAO) {
				d.EXPECT().MoveAliases(mock.Anything, spec.CategoryMerge{SourceID: id, TargetID: target}).Return(nil)
			},
			write: func(r CategoryRepository) error {
				return r.MoveAliases(ctx, spec.CategoryMerge{SourceID: id, TargetID: target})
			},
			want: categoryKeys(target),
		},
		{
			name: "marking a merge changes the fandom and everything already merged into it",
			given: func(d *dao.MockCategoryDAO) {
				d.EXPECT().ListMergedInto(mock.Anything, id).Return([]uuid.UUID{earlier}, nil)
				d.EXPECT().MarkMerged(mock.Anything, spec.CategoryMerge{SourceID: id, TargetID: target}).Return(nil)
			},
			write: func(r CategoryRepository) error {
				return r.MarkMerged(ctx, spec.CategoryMerge{SourceID: id, TargetID: target})
			},
			want: categoryKeys(id, earlier),
		},
		{
			name:  "approving",
			given: func(d *dao.MockCategoryDAO) { d.EXPECT().ApproveMedia(mock.Anything, id).Return(true, nil) },
			write: func(r CategoryRepository) error {
				_, err := r.ApproveMedia(ctx, id)
				return err
			},
			want: categoryKeys(id),
		},
		{
			name: "renaming a fandom",
			given: func(d *dao.MockCategoryDAO) {
				d.EXPECT().UpdateMediaName(mock.Anything, spec.CategoryRename{ID: id, Name: "Gosick"}).Return(true, nil)
			},
			write: func(r CategoryRepository) error {
				_, err := r.UpdateMediaName(ctx, spec.CategoryRename{ID: id, Name: "Gosick"})
				return err
			},
			want: categoryKeys(id),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			c, client := newValkeyCache(t)
			categoryDAO := dao.NewMockCategoryDAO(t)
			tt.given(categoryDAO)
			expectDel(t, client, tt.want...)

			// when
			err := tt.write(NewCategoryRepo(nil, categoryDAO, c))

			// then
			require.NoError(t, err)
		})
	}
}

func TestCategoryRepository_ANestedWriteLeavesTheCacheAloneUntilTheCommit(t *testing.T) {
	// given a write joining a transaction its caller has not committed yet
	c, client := newValkeyCache(t)
	categoryDAO := dao.NewMockCategoryDAO(t)
	tx := &sql.Tx{}
	id := uuid.New()
	categoryDAO.EXPECT().LockForCounting(mock.Anything, spec.CategoryCountLocks{IDs: []uuid.UUID{id}, FiledIn: []uuid.UUID{id}, Scopes: []string{model.NoFandomScope}}, []*sql.Tx{tx}).Return(nil)
	categoryDAO.EXPECT().Delete(mock.Anything, id, []*sql.Tx{tx}).Return(nil)
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

	// when
	err := NewCategoryRepo(nil, categoryDAO, c).Delete(context.Background(), id, tx)

	// then
	require.NoError(t, err)
}

func TestCategoryRepository_ChangingAKindOrDeletingLocksEveryCountItMovesFirst(t *testing.T) {
	id := uuid.New()
	ctx := context.Background()

	tests := []struct {
		name  string
		given func(d *dao.MockCategoryDAO, joined []*sql.Tx)
		write func(r CategoryRepository, tx *sql.Tx) error
	}{
		{
			name: "changing the media type",
			given: func(d *dao.MockCategoryDAO, joined []*sql.Tx) {
				mock.InOrder(
					d.EXPECT().LockForCounting(mock.Anything, spec.CategoryCountLocks{IDs: []uuid.UUID{id}, FiledIn: []uuid.UUID{id}, Scopes: []string{"books"}}, joined).Return(nil).Call,
					d.EXPECT().SetMediaType(mock.Anything, spec.CategoryMediaTypeChange{ID: id, MediaType: "books"}, joined).Return(true, nil).Call,
				)
			},
			write: func(r CategoryRepository, tx *sql.Tx) error {
				_, err := r.SetMediaType(ctx, spec.CategoryMediaTypeChange{ID: id, MediaType: "books"}, tx)
				return err
			},
		},
		{
			name: "deleting",
			given: func(d *dao.MockCategoryDAO, joined []*sql.Tx) {
				mock.InOrder(
					d.EXPECT().LockForCounting(mock.Anything, spec.CategoryCountLocks{IDs: []uuid.UUID{id}, FiledIn: []uuid.UUID{id}, Scopes: []string{model.NoFandomScope}}, joined).Return(nil).Call,
					d.EXPECT().Delete(mock.Anything, id, joined).Return(nil).Call,
				)
			},
			write: func(r CategoryRepository, tx *sql.Tx) error { return r.Delete(ctx, id, tx) },
		},
		{
			name: "marking a universe deleted",
			given: func(d *dao.MockCategoryDAO, joined []*sql.Tx) {
				mock.InOrder(
					d.EXPECT().LockForCounting(mock.Anything, spec.CategoryCountLocks{IDs: []uuid.UUID{id}, FiledIn: []uuid.UUID{id}}, joined).Return(nil).Call,
					d.EXPECT().MarkUniverseDeleted(mock.Anything, spec.UniverseDelete{CategoryID: id}, joined).Return(nil).Call,
				)
			},
			write: func(r CategoryRepository, tx *sql.Tx) error {
				return r.MarkUniverseDeleted(ctx, spec.UniverseDelete{CategoryID: id}, tx)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given a caller's transaction, so the fandom is cleared from the cache only after it commits
			c, client := newValkeyCache(t)
			categoryDAO := dao.NewMockCategoryDAO(t)
			tx := &sql.Tx{}
			tt.given(categoryDAO, []*sql.Tx{tx})
			client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

			// when
			err := tt.write(NewCategoryRepo(nil, categoryDAO, c), tx)

			// then
			require.NoError(t, err)
		})
	}
}

func TestCharacterRepository_ANestedWriteLeavesTheCacheAloneUntilTheCommit(t *testing.T) {
	// given a write joining a transaction its caller has not committed yet
	c, client := newValkeyCache(t)
	characterDAO := dao.NewMockCharacterDAO(t)
	tx := &sql.Tx{}
	deleting := model.CharacterSummary{ID: uuid.New(), CategoryID: new(uuid.New())}
	characterDAO.EXPECT().ListByIDs(mock.Anything, []uuid.UUID{deleting.ID}, []*sql.Tx{tx}).Return([]model.CharacterSummary{deleting}, nil)
	characterDAO.EXPECT().ListRelatedTo(mock.Anything, []uuid.UUID{deleting.ID}, []*sql.Tx{tx}).Return(nil, nil)
	characterDAO.EXPECT().Delete(mock.Anything, deleting.ID, []*sql.Tx{tx}).Return(nil)
	client.EXPECT().Do(gomock.Any(), gomock.Any()).Times(0)

	// when
	err := NewCharacterRepo(nil, characterDAO, c).Delete(context.Background(), deleting.ID, tx)

	// then
	require.NoError(t, err)
}

func TestListedRepository_LinkingTitlesInvalidatesTheFandomTheyAreOn(t *testing.T) {
	id, target := uuid.New(), uuid.New()
	ctx := context.Background()
	link := spec.ExternalLink{Chain: spec.ExternalChain{CategoryID: id}}
	claim := spec.ExternalTitleCategory{CategoryID: id}
	merge := spec.CategoryMerge{SourceID: id, TargetID: target}

	tests := []struct {
		name  string
		given func(d *dao.MockListedDAO)
		write func(r ListedRepository) error
		want  []cache.Key
	}{
		{
			name:  "a title claimed by a fandom",
			given: func(d *dao.MockListedDAO) { d.EXPECT().SetTitleCategory(mock.Anything, claim).Return(nil) },
			write: func(r ListedRepository) error { return r.SetTitleCategory(ctx, claim) },
			want:  categoryKeys(id),
		},
		{
			name:  "a franchise finishing linking",
			given: func(d *dao.MockListedDAO) { d.EXPECT().LinkTitles(mock.Anything, link).Return(nil) },
			write: func(r ListedRepository) error { return r.LinkTitles(ctx, link) },
			want:  categoryKeys(id),
		},
		{
			name:  "titles moving between fandoms",
			given: func(d *dao.MockListedDAO) { d.EXPECT().RepointTitles(mock.Anything, merge).Return(nil) },
			write: func(r ListedRepository) error { return r.RepointTitles(ctx, merge) },
			want:  categoryKeys(id, target),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			c, client := newValkeyCache(t)
			listed := dao.NewMockListedDAO(t)
			tt.given(listed)
			expectDel(t, client, tt.want...)

			// when
			err := tt.write(NewListedRepo(nil, listed, c, nil, nil, nil, nil, nil))

			// then
			require.NoError(t, err)
		})
	}
}
