package repository

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	LorePageRepository interface {
		dao.LorePageDAO
		RemoveLorePage(ctx context.Context, categoryID, pageID uuid.UUID, tx ...*sql.Tx) error
		ReorderLore(ctx context.Context, s spec.LoreOrder, tx ...*sql.Tx) error
	}

	lorePageRepository struct {
		dao.LorePageDAO

		db *sql.DB
	}
)

func NewLorePageRepo(handle *sql.DB, d dao.LorePageDAO) LorePageRepository {
	return &lorePageRepository{LorePageDAO: d, db: handle}
}

func (r *lorePageRepository) RemoveLorePage(ctx context.Context, categoryID, pageID uuid.UUID, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.DeleteLorePage(ctx, pageID, tx); err != nil {
			return err
		}

		return r.RenumberLorePages(ctx, categoryID, tx)
	})
}

func (r *lorePageRepository) ReorderLore(ctx context.Context, s spec.LoreOrder, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		for position, pageID := range s.PageIDs {
			if err := r.SetLorePagePosition(ctx, s.CategoryID, pageID, position+1, tx); err != nil {
				return err
			}
		}

		return nil
	})
}
