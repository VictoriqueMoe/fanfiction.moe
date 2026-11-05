package repository

import (
	"context"
	"database/sql"
	"slices"

	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	UniverseRepository interface {
		dao.UniverseDAO
		SaveDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		RemoveLorePage(ctx context.Context, categoryID, pageID uuid.UUID, tx ...*sql.Tx) error
		ReorderLore(ctx context.Context, s spec.LoreOrder, tx ...*sql.Tx) error
		ReplaceRelationships(ctx context.Context, s spec.CharacterRelationships, tx ...*sql.Tx) error
	}

	InspirationRepository interface {
		dao.InspirationDAO
		Replace(ctx context.Context, s spec.FanficInspirations, tx ...*sql.Tx) ([]uuid.UUID, error)
	}

	universeRepository struct {
		dao.UniverseDAO

		db *sql.DB
	}

	inspirationRepository struct {
		dao.InspirationDAO

		db *sql.DB
	}
)

func NewUniverseRepo(handle *sql.DB, d dao.UniverseDAO) UniverseRepository {
	return &universeRepository{UniverseDAO: d, db: handle}
}

func NewInspirationRepo(handle *sql.DB, d dao.InspirationDAO) InspirationRepository {
	return &inspirationRepository{InspirationDAO: d, db: handle}
}

func (r *universeRepository) SaveDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.UpdateDetails(ctx, s, tx); err != nil {
			return err
		}

		return r.Rename(ctx, s, tx)
	})
}

func (r *universeRepository) RemoveLorePage(ctx context.Context, categoryID, pageID uuid.UUID, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.DeleteLorePage(ctx, pageID, tx); err != nil {
			return err
		}

		return r.RenumberLorePages(ctx, categoryID, tx)
	})
}

func (r *universeRepository) ReorderLore(ctx context.Context, s spec.LoreOrder, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		for position, pageID := range s.PageIDs {
			if err := r.SetLorePagePosition(ctx, s.CategoryID, pageID, position+1, tx); err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *universeRepository) ReplaceRelationships(ctx context.Context, s spec.CharacterRelationships, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.DeleteCharacterRelationships(ctx, s.CharacterID, tx); err != nil {
			return err
		}

		for _, relationship := range s.Relationships {
			if err := r.AddCharacterRelationship(ctx, s.CharacterID, relationship, tx); err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *inspirationRepository) Replace(ctx context.Context, s spec.FanficInspirations, tx ...*sql.Tx) ([]uuid.UUID, error) {
	var added []uuid.UUID
	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		current, err := r.ListInspiredByIDs(ctx, s.FanficID, tx)
		if err != nil {
			return err
		}

		for _, id := range current {
			if slices.Contains(s.InspiredByIDs, id) {
				continue
			}

			if err := r.Delete(ctx, spec.FanficInspiration{FanficID: s.FanficID, InspiredByID: id}, tx); err != nil {
				return err
			}
		}

		for _, id := range s.InspiredByIDs {
			inserted, err := r.Add(ctx, spec.FanficInspiration{FanficID: s.FanficID, InspiredByID: id}, tx)
			if err != nil {
				return err
			}

			if inserted {
				added = append(added, id)
			}
		}

		return nil
	})

	return added, err
}
