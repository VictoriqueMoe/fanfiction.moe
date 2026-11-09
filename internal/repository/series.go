package repository

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model/spec"
)

type (
	SeriesRepository interface {
		dao.SeriesDAO
		AddFanfic(ctx context.Context, s spec.SeriesFanficRef, tx ...*sql.Tx) (bool, error)
		RemoveFanfic(ctx context.Context, s spec.SeriesFanficRef, tx ...*sql.Tx) (bool, error)
		Reorder(ctx context.Context, s spec.SeriesOrder, tx ...*sql.Tx) error
	}

	seriesRepository struct {
		dao.SeriesDAO

		db *sql.DB
	}
)

func NewSeriesRepo(handle *sql.DB, d dao.SeriesDAO) SeriesRepository {
	return &seriesRepository{SeriesDAO: d, db: handle}
}

func (r *seriesRepository) AddFanfic(ctx context.Context, s spec.SeriesFanficRef, tx ...*sql.Tx) (bool, error) {
	added := false
	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		var err error
		added, err = r.Append(ctx, s, tx)
		if err != nil {
			return err
		}

		return r.Touch(ctx, s.SeriesID, tx)
	})

	return added, err
}

func (r *seriesRepository) RemoveFanfic(ctx context.Context, s spec.SeriesFanficRef, tx ...*sql.Tx) (bool, error) {
	removed := false
	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		var err error
		removed, err = r.Remove(ctx, s, tx)
		if err != nil || !removed {
			return err
		}

		if err := r.Renumber(ctx, s.SeriesID, tx); err != nil {
			return err
		}

		return r.Touch(ctx, s.SeriesID, tx)
	})

	return removed, err
}

func (r *seriesRepository) Reorder(ctx context.Context, s spec.SeriesOrder, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		for position, fanficID := range s.FanficIDs {
			ref := spec.SeriesFanficRef{SeriesID: s.SeriesID, FanficID: fanficID}
			if err := r.SetPosition(ctx, ref, position+1, tx); err != nil {
				return fmt.Errorf("reorder series: %w", err)
			}
		}

		return r.Touch(ctx, s.SeriesID, tx)
	})
}
