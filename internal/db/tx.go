package db

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
)

type (
	DBTX interface {
		ExecContext(context.Context, string, ...any) (sql.Result, error)
		PrepareContext(context.Context, string) (*sql.Stmt, error)
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
		QueryRowContext(context.Context, string, ...any) *sql.Row
	}
)

var (
	commitHooksMu sync.Mutex
	commitHooks   = map[*sql.Tx][]func(){}
)

func AfterCommit(tx []*sql.Tx, hook func()) {
	joined := joinedTx(tx)
	if joined == nil {
		hook()
		return
	}

	commitHooksMu.Lock()
	defer commitHooksMu.Unlock()

	commitHooks[joined] = append(commitHooks[joined], hook)
}

func takeCommitHooks(tx *sql.Tx) []func() {
	commitHooksMu.Lock()
	defer commitHooksMu.Unlock()

	hooks := commitHooks[tx]
	delete(commitHooks, tx)

	return hooks
}

func joinedTx(tx []*sql.Tx) *sql.Tx {
	if len(tx) > 0 && tx[0] != nil {
		return tx[0]
	}

	return nil
}

func TxOrDB(db *sql.DB, tx []*sql.Tx) DBTX {
	if joined := joinedTx(tx); joined != nil {
		return joined
	}

	return db
}

func withTx(ctx context.Context, db *sql.DB, opts *sql.TxOptions, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		takeCommitHooks(tx)
		_ = tx.Rollback()
	}()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	for _, hook := range takeCommitHooks(tx) {
		hook()
	}

	return nil
}

func WithTx(ctx context.Context, db *sql.DB, tx []*sql.Tx, fn func(*sql.Tx) error) error {
	if joined := joinedTx(tx); joined != nil {
		return fn(joined)
	}

	return withTx(ctx, db, nil, fn)
}

func WithReadTx(ctx context.Context, db *sql.DB, tx []*sql.Tx, fn func(*sql.Tx) error) error {
	if joinedTx(tx) != nil {
		return ErrInboundTx
	}

	return withTx(ctx, db, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}, fn)
}
