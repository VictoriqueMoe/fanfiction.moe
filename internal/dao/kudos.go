package dao

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model/spec"
)

type (
	KudosDAO interface {
		Add(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (bool, error)
		Remove(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (bool, error)
		Has(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (bool, error)
	}

	kudosDAO struct {
		db *sql.DB
	}
)

func (r *kudosDAO) Add(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (bool, error) {
	added, err := genQueries(r.db, tx).AddKudos(ctx, sqlcgen.AddKudosParams{FanficID: s.FanficID, UserID: s.UserID})
	if err != nil {
		return false, fmt.Errorf("add kudos: %w", err)
	}

	return added > 0, nil
}

func (r *kudosDAO) Remove(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (bool, error) {
	removed, err := genQueries(r.db, tx).RemoveKudos(ctx, sqlcgen.RemoveKudosParams{FanficID: s.FanficID, UserID: s.UserID})
	if err != nil {
		return false, fmt.Errorf("remove kudos: %w", err)
	}

	return removed > 0, nil
}

func (r *kudosDAO) Has(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (bool, error) {
	has, err := genQueries(r.db, tx).HasKudos(ctx, sqlcgen.HasKudosParams{FanficID: s.FanficID, UserID: s.UserID})
	if err != nil {
		return false, fmt.Errorf("check kudos: %w", err)
	}

	return has, nil
}
