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

func (r *categoryRepository) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Category, error) {
	if len(tx) > 0 {
		return r.CategoryDAO.GetByID(ctx, id, tx...)
	}

	return r.cache.Load(ctx, cache.Category.Key(id.String()), func(ctx context.Context) (*model.Category, error) {
		return r.CategoryDAO.GetByID(ctx, id)
	})
}

func (r *categoryRepository) AddListedAliases(ctx context.Context, s spec.ExternalAliases, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.AddListedAliases(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.CategoryID)

	return nil
}

func (r *categoryRepository) MoveListedAliases(ctx context.Context, s spec.FandomAliasMove, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.MoveListedAliases(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.SourceID, s.TargetID)

	return nil
}

func (r *categoryRepository) UpdateUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.UpdateUniverseDetails(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.CategoryID)

	return nil
}

func (r *categoryRepository) UpdateUniverseCover(ctx context.Context, s spec.UniverseCoverUpdate, tx ...*sql.Tx) error {
	if err := r.CategoryDAO.UpdateUniverseCover(ctx, s, tx...); err != nil {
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
	var changed bool

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		locks := spec.CountLocks{IDs: []uuid.UUID{s.ID}, FiledIn: []uuid.UUID{s.ID}, Scopes: []string{s.MediaType}}
		if err := r.CategoryDAO.LockForCounting(ctx, locks, tx); err != nil {
			return err
		}

		var err error
		changed, err = r.CategoryDAO.SetMediaType(ctx, s, tx)

		return err
	})
	if err != nil {
		return false, err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.ID)

	return changed, nil
}

func (r *categoryRepository) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		locks := spec.CountLocks{IDs: []uuid.UUID{id}, FiledIn: []uuid.UUID{id}, Scopes: []string{model.NoFandomScope}}
		if err := r.CategoryDAO.LockForCounting(ctx, locks, tx); err != nil {
			return err
		}

		return r.CategoryDAO.Delete(ctx, id, tx)
	})
	if err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, id)

	return nil
}

func (r *categoryRepository) MarkUniverseDeleted(ctx context.Context, s spec.UniverseDelete, tx ...*sql.Tx) error {
	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		locks := spec.CountLocks{IDs: []uuid.UUID{s.CategoryID}, FiledIn: []uuid.UUID{s.CategoryID}}
		if err := r.CategoryDAO.LockForCounting(ctx, locks, tx); err != nil {
			return err
		}

		return r.CategoryDAO.MarkUniverseDeleted(ctx, s, tx)
	})
	if err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.CategoryID)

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
	keys := make([]cache.Key, 0, len(categoryIDs))
	for _, id := range categoryIDs {
		keys = append(keys, cache.Category.Key(id.String()))
	}

	invalidateAfterCommit(ctx, c, tx, keys)
}
