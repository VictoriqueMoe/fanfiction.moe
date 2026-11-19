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
		GetUser(ctx context.Context, token string, tx ...*sql.Tx) (*model.User, error)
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

func (r *sessionDAO) GetUser(ctx context.Context, presented string, tx ...*sql.Tx) (*model.User, error) {
	row, err := genQueries(r.db, tx).GetSessionUser(ctx, token.Hash(presented))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query session user: %w", err)
	}

	joined := embeddedUserRow(row.User, row.Role)
	joined.Settings = row.Settings
	joined.RolePermissions = row.RolePermissions

	user, err := toUserModel(joined)
	if err != nil {
		return nil, err
	}

	return &user, nil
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
