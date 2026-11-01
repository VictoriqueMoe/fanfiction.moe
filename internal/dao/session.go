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
	"fanfiction.moe/internal/token"
)

type (
	SessionDAO interface {
		Create(ctx context.Context, s spec.NewSession, tx ...*sql.Tx) error
		GetUserID(ctx context.Context, token string, tx ...*sql.Tx) (uuid.UUID, time.Time, error)
		GetAuthState(ctx context.Context, token string, tx ...*sql.Tx) (model.SessionAuthState, error)
		Delete(ctx context.Context, token string, tx ...*sql.Tx) error
		DeleteAllForUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error
		DeleteAllForUserExcept(ctx context.Context, s spec.SessionDeletionExcept, tx ...*sql.Tx) error
		CleanExpired(ctx context.Context, tx ...*sql.Tx) (int, error)
	}

	sessionDAO struct {
		db *sql.DB
	}
)

func (r *sessionDAO) Create(ctx context.Context, s spec.NewSession, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).CreateSession(ctx, sqlcgen.CreateSessionParams{
		Token:     token.Hash(s.Token),
		UserID:    s.UserID,
		ExpiresAt: s.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}

	return nil
}

func (r *sessionDAO) GetUserID(ctx context.Context, presented string, tx ...*sql.Tx) (uuid.UUID, time.Time, error) {
	row, err := genQueries(r.db, tx).GetSessionUserID(ctx, token.Hash(presented))
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, time.Time{}, fmt.Errorf("session not found")
	}
	if err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("query session: %w", err)
	}

	return row.UserID, row.ExpiresAt, nil
}

func (r *sessionDAO) GetAuthState(ctx context.Context, presented string, tx ...*sql.Tx) (model.SessionAuthState, error) {
	row, err := genQueries(r.db, tx).GetSessionAuthState(ctx, token.Hash(presented))
	if errors.Is(err, sql.ErrNoRows) {
		return model.SessionAuthState{}, fmt.Errorf("session not found")
	}
	if err != nil {
		return model.SessionAuthState{}, fmt.Errorf("query session auth state: %w", err)
	}

	return model.SessionAuthState{
		UserID:                    row.UserID,
		ExpiresAt:                 row.ExpiresAt,
		Banned:                    row.Banned,
		Locked:                    row.Locked,
		RequiresEmailVerification: row.RequiresEmailVerification,
	}, nil
}

func (r *sessionDAO) Delete(ctx context.Context, presented string, tx ...*sql.Tx) error {
	return genQueries(r.db, tx).DeleteSession(ctx, token.Hash(presented))
}

func (r *sessionDAO) DeleteAllForUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) error {
	return genQueries(r.db, tx).DeleteSessionsForUser(ctx, userID)
}

func (r *sessionDAO) DeleteAllForUserExcept(ctx context.Context, s spec.SessionDeletionExcept, tx ...*sql.Tx) error {
	return genQueries(r.db, tx).DeleteSessionsForUserExcept(ctx, sqlcgen.DeleteSessionsForUserExceptParams{
		UserID: s.UserID,
		Token:  token.Hash(s.KeepToken),
	})
}

func (r *sessionDAO) CleanExpired(ctx context.Context, tx ...*sql.Tx) (int, error) {
	n, err := genQueries(r.db, tx).DeleteExpiredSessions(ctx, time.Now())
	if err != nil {
		return 0, fmt.Errorf("clean expired sessions: %w", err)
	}

	return int(n), nil
}
