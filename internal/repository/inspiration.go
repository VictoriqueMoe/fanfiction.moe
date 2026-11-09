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
	InspirationRepository interface {
		dao.InspirationDAO
		Replace(ctx context.Context, s spec.FanficInspirations, tx ...*sql.Tx) ([]uuid.UUID, error)
	}

	inspirationRepository struct {
		dao.InspirationDAO

		db *sql.DB
	}
)

func NewInspirationRepo(handle *sql.DB, d dao.InspirationDAO) InspirationRepository {
	return &inspirationRepository{InspirationDAO: d, db: handle}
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
