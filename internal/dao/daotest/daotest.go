package daotest

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	appdb "fanfiction.moe/internal/db"
	"fanfiction.moe/internal/db/dbtest"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/store"

	"github.com/stretchr/testify/require"
)

const (
	templateDBName = "fanfiction_template"
)

var (
	templateOnce sync.Once
	templateErr  error
)

func ensureTemplate() {
	templateOnce.Do(func() {
		if err := dbtest.EnsureRunning(); err != nil {
			templateErr = err
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		if err := dbtest.CreateDatabase(ctx, templateDBName); err != nil {
			templateErr = err
			return
		}

		templateDB, err := appdb.Open(dbtest.DSNFor(templateDBName))
		if err != nil {
			templateErr = fmt.Errorf("open template db: %w", err)
			return
		}

		if err := appdb.Migrate(templateDB); err != nil {
			_ = templateDB.Close()
			templateErr = fmt.Errorf("migrate template db: %w", err)
			return
		}

		if err := templateDB.Close(); err != nil {
			templateErr = fmt.Errorf("close template db: %w", err)
			return
		}

		if err := dbtest.MarkAsTemplate(ctx, templateDBName); err != nil {
			templateErr = err
			return
		}
	})
}

func NewDB(t *testing.T) *sql.DB {
	t.Helper()
	ensureTemplate()
	require.NoError(t, templateErr)
	return dbtest.NewDatabaseFromTemplate(t, templateDBName)
}

func NewRepos(t *testing.T) *repository.Repositories {
	t.Helper()
	return store.New(NewDB(t), nil)
}
