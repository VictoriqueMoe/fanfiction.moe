package dao_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAfterCommit_RunsStraightAwayOutsideATransaction(t *testing.T) {
	// given
	ran := false

	// when
	db.AfterCommit(nil, func() { ran = true })

	// then
	assert.True(t, ran)
}

func TestAfterCommit_WaitsForTheOutermostCommitAndSeesTheCommittedWrite(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	user := daotest.CreateUser(t, repos)
	var created uuid.UUID
	calls, visible := 0, 0
	duringTransaction := 0

	// when a nested transaction registers the hook
	err := db.WithTx(ctx, repos.DB(), nil, func(tx *sql.Tx) error {
		innerErr := db.WithTx(ctx, repos.DB(), []*sql.Tx{tx}, func(tx *sql.Tx) error {
			var err error

			created, err = repos.Category.CreateMedia(ctx, spec.NewMediaCategory{MediaType: "anime", Name: "Gosick", CreatedBy: user.ID}, tx)
			if err != nil {
				return err
			}

			db.AfterCommit([]*sql.Tx{tx}, func() {
				calls++
				require.NoError(t, repos.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM categories WHERE id = $1", created).Scan(&visible))
			})

			return nil
		})

		duringTransaction = calls

		return innerErr
	})

	// then
	require.NoError(t, err)
	assert.Zero(t, duringTransaction)
	assert.Equal(t, 1, calls)
	assert.Equal(t, 1, visible)
}

func TestAfterCommit_NeverRunsWhenTheTransactionRollsBack(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	failure := errors.New("changed my mind")
	ran := false

	// when
	err := db.WithTx(context.Background(), repos.DB(), nil, func(tx *sql.Tx) error {
		db.AfterCommit([]*sql.Tx{tx}, func() { ran = true })

		return failure
	})

	// then
	require.ErrorIs(t, err, failure)
	assert.False(t, ran)
}
