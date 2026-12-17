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
	PushInstallationRepository interface {
		dao.PushInstallationDAO

		Register(ctx context.Context, s spec.NewPushInstallation, tx ...*sql.Tx) error
	}

	pushInstallationRepository struct {
		dao.PushInstallationDAO

		db *sql.DB
	}
)

func NewPushInstallationRepo(database *sql.DB, d dao.PushInstallationDAO) PushInstallationRepository {
	return &pushInstallationRepository{PushInstallationDAO: d, db: database}
}

func (r *pushInstallationRepository) Register(ctx context.Context, s spec.NewPushInstallation, tx ...*sql.Tx) error {
	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.PushInstallationDAO.DeleteFor(ctx, s, tx); err != nil {
			return err
		}

		return r.PushInstallationDAO.Create(ctx, s, tx)
	})
	if err != nil {
		return fmt.Errorf("register a phone for push: %w", err)
	}

	return nil
}
