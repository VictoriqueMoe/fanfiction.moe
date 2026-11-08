package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model/spec"
)

type (
	CategoryRepository interface {
		dao.CategoryDAO
		SaveUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		Rename(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) error
	}

	categoryRepository struct {
		dao.CategoryDAO

		db *sql.DB
	}
)

func NewCategoryRepo(handle *sql.DB, d dao.CategoryDAO) CategoryRepository {
	return &categoryRepository{CategoryDAO: d, db: handle}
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
