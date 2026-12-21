package dao

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/token"
)

type (
	PushInstallationDAO interface {
		Create(ctx context.Context, s spec.NewPushInstallation, tx ...*sql.Tx) error
		DeleteFor(ctx context.Context, s spec.NewPushInstallation, tx ...*sql.Tx) error
		ListForUsers(ctx context.Context, userIDs []uuid.UUID, tx ...*sql.Tx) ([]model.PushInstallation, error)
		DeleteMany(ctx context.Context, ids []string, tx ...*sql.Tx) error
	}

	pushInstallationDAO struct {
		db *sql.DB
	}
)

func (r *pushInstallationDAO) Create(ctx context.Context, s spec.NewPushInstallation, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).CreatePushInstallation(ctx, sqlcgen.CreatePushInstallationParams{
		InstallationID: s.ID,
		SessionToken:   token.Hash(s.SessionToken),
	})
	if err != nil {
		return fmt.Errorf("insert push installation: %w", err)
	}

	return nil
}

func (r *pushInstallationDAO) DeleteFor(ctx context.Context, s spec.NewPushInstallation, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).DeletePushInstallationsFor(ctx, sqlcgen.DeletePushInstallationsForParams{
		InstallationID: s.ID,
		SessionToken:   token.Hash(s.SessionToken),
	})
	if err != nil {
		return fmt.Errorf("delete the push installation of a phone or session: %w", err)
	}

	return nil
}

func (r *pushInstallationDAO) ListForUsers(ctx context.Context, userIDs []uuid.UUID, tx ...*sql.Tx) ([]model.PushInstallation, error) {
	rows, err := genQueries(r.db, tx).ListPushInstallations(ctx, userIDs)
	if err != nil {
		return nil, fmt.Errorf("list push installations: %w", err)
	}

	installations := make([]model.PushInstallation, 0, len(rows))
	for _, row := range rows {
		installations = append(installations, model.PushInstallation{ID: row.InstallationID, UserID: row.UserID})
	}

	return installations, nil
}

func (r *pushInstallationDAO) DeleteMany(ctx context.Context, ids []string, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeletePushInstallations(ctx, ids); err != nil {
		return fmt.Errorf("delete push installations: %w", err)
	}

	return nil
}
