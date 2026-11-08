package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	EmailVerificationDAO interface {
		Create(ctx context.Context, s spec.NewEmailVerification, tx ...*sql.Tx) error
		GetByTokenHash(ctx context.Context, tokenHash string, tx ...*sql.Tx) (*model.EmailVerificationToken, error)
		MarkUsed(ctx context.Context, tokenHash string, tx ...*sql.Tx) error
		DeleteUnusedForUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error
		DeletePendingEmailChangesForUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error
		CleanExpired(ctx context.Context, tx ...*sql.Tx) (int, error)
	}

	emailVerificationDAO struct {
		db *sql.DB
	}
)

func (r *emailVerificationDAO) Create(ctx context.Context, s spec.NewEmailVerification, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).CreateEmailVerificationToken(ctx, sqlcgen.CreateEmailVerificationTokenParams{
		TokenHash:    s.TokenHash,
		UserID:       s.UserID,
		PendingEmail: sql.NullString{String: s.PendingEmail, Valid: s.PendingEmail != ""},
		ExpiresAt:    s.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("create email verification token: %w", err)
	}

	return nil
}

func (r *emailVerificationDAO) GetByTokenHash(ctx context.Context, tokenHash string, tx ...*sql.Tx) (*model.EmailVerificationToken, error) {
	row, err := genQueries(r.db, tx).GetEmailVerificationByTokenHash(ctx, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get email verification token: %w", err)
	}

	t := model.EmailVerificationToken{
		TokenHash:    row.TokenHash,
		UserID:       row.UserID,
		PendingEmail: row.PendingEmail.String,
		CurrentEmail: row.CurrentEmail,
		ExpiresAt:    row.ExpiresAt,
		CreatedAt:    row.CreatedAt,
	}

	if row.UsedAt.Valid {
		t.UsedAt = new(row.UsedAt.Time)
	}

	return &t, nil
}

func (r *emailVerificationDAO) MarkUsed(ctx context.Context, tokenHash string, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MarkEmailVerificationUsed(ctx, tokenHash); err != nil {
		return fmt.Errorf("mark email verification token used: %w", err)
	}

	return nil
}

func (r *emailVerificationDAO) DeleteUnusedForUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteUnusedEmailVerificationsForUser(ctx, userID); err != nil {
		return fmt.Errorf("delete unused email verification tokens: %w", err)
	}

	return nil
}

func (r *emailVerificationDAO) DeletePendingEmailChangesForUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeletePendingEmailChangesForUser(ctx, userID); err != nil {
		return fmt.Errorf("delete pending email changes: %w", err)
	}

	return nil
}

func (r *emailVerificationDAO) CleanExpired(ctx context.Context, tx ...*sql.Tx) (int, error) {
	n, err := genQueries(r.db, tx).DeleteExpiredEmailVerifications(ctx, time.Now())
	if err != nil {
		return 0, fmt.Errorf("clean expired email verifications: %w", err)
	}

	return int(n), nil
}
