package repository

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	CategoryRepository interface {
		dao.CategoryDAO
		SaveUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		Rename(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) error
	}

	categoryRepository struct {
		dao.CategoryDAO

		cache *cache.Manager
		db    *sql.DB
	}
)

func NewCategoryRepo(handle *sql.DB, d dao.CategoryDAO, cache *cache.Manager) CategoryRepository {
	return &categoryRepository{CategoryDAO: d, cache: cache, db: handle}
}

func (r *categoryRepository) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CategoryRow, error) {
	if len(tx) > 0 {
		return r.CategoryDAO.GetByID(ctx, id, tx...)
	}

	return r.cache.Load(ctx, cache.Category.Key(id.String()), func(ctx context.Context) (*model.CategoryRow, error) {
		return r.CategoryDAO.GetByID(ctx, id)
	})
}

func (r *categoryRepository) Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error) {
	if len(tx) > 0 || len(ids) != 1 {
		return r.CategoryDAO.Aliases(ctx, ids, tx...)
	}

	return r.cache.Load(ctx, cache.CategoryAliases.Key(ids[0].String()), func(ctx context.Context) (map[uuid.UUID][]string, error) {
		return r.CategoryDAO.Aliases(ctx, ids)
	})
}

func (r *categoryRepository) ReviewListedFandom(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.ReviewListedFandom(ctx, id, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, id)

	return nil
}

func (r *categoryRepository) AddListedAliases(ctx context.Context, s spec.ExternalAliases, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.AddListedAliases(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.CategoryID)

	return nil
}

func (r *categoryRepository) UpdateUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.UpdateUniverseDetails(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.CategoryID)

	return nil
}

func (r *categoryRepository) RenameUniverse(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.RenameUniverse(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.CategoryID)

	return nil
}

func (r *categoryRepository) AddAlias(ctx context.Context, categoryID uuid.UUID, alias string, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.AddAlias(ctx, categoryID, alias, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, categoryID)

	return nil
}

func (r *categoryRepository) MoveAliases(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.MoveAliases(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.TargetID)

	return nil
}

func (r *categoryRepository) MarkMerged(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	mergedBefore, err := r.CategoryDAO.ListMergedInto(ctx, s.SourceID, tx...)
	if err != nil {
		return err
	}

	if err := r.CategoryDAO.MarkMerged(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, slices.Concat([]uuid.UUID{s.SourceID}, mergedBefore)...)

	return nil
}

func (r *categoryRepository) ApproveMedia(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	approved, err := r.CategoryDAO.ApproveMedia(ctx, id, tx...)
	if err != nil {
		return false, err
	}

	invalidateCategoryCache(ctx, r.cache, tx, id)

	return approved, nil
}

func (r *categoryRepository) UpdateMediaName(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) (bool, error) {
	renamed, err := r.CategoryDAO.UpdateMediaName(ctx, s, tx...)
	if err != nil {
		return false, err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.ID)

	return renamed, nil
}

func (r *categoryRepository) SetMediaType(ctx context.Context, s spec.CategoryMediaTypeChange, tx ...*sql.Tx) (bool, error) {
	changed, err := r.CategoryDAO.SetMediaType(ctx, s, tx...)
	if err != nil {
		return false, err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.ID)

	return changed, nil
}

func (r *categoryRepository) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.Delete(ctx, id, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, id)

	return nil
}

func (r *categoryRepository) SaveUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.UpdateUniverseDetails(ctx, s, tx); err != nil {
			return err
		}

		return r.RenameUniverse(ctx, s, tx)
	})
}

func (r *categoryRepository) Rename(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		current, err := r.GetByID(ctx, s.ID, tx)
		if err != nil {
			return err
		}
		if current == nil {
			return fmt.Errorf("rename category %s: %w", s.ID, daoerr.ErrNotFound)
		}

		renamed, err := r.UpdateMediaName(ctx, s, tx)
		if err != nil {
			return err
		}
		if !renamed {
			return fmt.Errorf("rename category %s: %w", s.ID, daoerr.ErrNotFound)
		}

		if strings.EqualFold(current.Name, s.Name) {
			return nil
		}

		return r.AddAlias(ctx, s.ID, current.Name, tx)
	})
}

func invalidateCategoryCache(ctx context.Context, c *cache.Manager, tx []*sql.Tx, categoryIDs ...uuid.UUID) {
	keys := make([]cache.Key, 0, 2*len(categoryIDs))
	for _, id := range categoryIDs {
		keys = append(keys, cache.Category.Key(id.String()), cache.CategoryAliases.Key(id.String()))
	}

	invalidateAfterCommit(ctx, c, tx, keys)
}
