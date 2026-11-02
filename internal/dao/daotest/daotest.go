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
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/password"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/store"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const (
	TestUserPassword = "password123"
	templateDBName   = "fanfiction_template"
)

var (
	hashOnce   sync.Once
	cachedHash string

	templateOnce sync.Once
	templateErr  error
)

type (
	UserOpt func(*userOpts)

	userOpts struct {
		username    string
		password    string
		displayName string
		email       string
	}
)

func testPasswordHash(t *testing.T) string {
	t.Helper()
	hashOnce.Do(func() {
		h, err := password.Current().Hash(context.Background(), TestUserPassword)
		if err != nil {
			panic(err)
		}
		cachedHash = h
	})
	return cachedHash
}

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

func WithUsername(u string) UserOpt {
	return func(o *userOpts) {
		o.username = u
	}
}

func WithEmail(e string) UserOpt {
	return func(o *userOpts) {
		o.email = e
	}
}

func WithDisplayName(d string) UserOpt {
	return func(o *userOpts) {
		o.displayName = d
	}
}

func WithPassword(p string) UserOpt {
	return func(o *userOpts) {
		o.password = p
	}
}

func CreateUser(t *testing.T, repos *repository.Repositories, opts ...UserOpt) *model.User {
	t.Helper()
	o := userOpts{
		username:    "user_" + uuid.New().String()[:8],
		password:    TestUserPassword,
		displayName: "Test User",
	}
	for _, opt := range opts {
		opt(&o)
	}
	if o.password != TestUserPassword {
		hash, err := password.Current().Hash(context.Background(), o.password)
		require.NoError(t, err)

		u, err := repos.User.Create(context.Background(), spec.NewUser{
			Username:     o.username,
			Email:        o.email,
			PasswordHash: hash,
			DisplayName:  o.displayName,
		})
		require.NoError(t, err)
		return u
	}

	id := uuid.New()
	_, err := repos.DB().ExecContext(
		context.Background(),
		`INSERT INTO users (id, username, email, password_hash, display_name) VALUES ($1, $2, $3, $4, $5)`,
		id, o.username, o.email, testPasswordHash(t), o.displayName,
	)
	require.NoError(t, err)
	return &model.User{ID: id, Username: o.username, Email: o.email, DisplayName: o.displayName}
}

func CreateSession(t *testing.T, repos *repository.Repositories, userID uuid.UUID) string {
	t.Helper()
	token := uuid.NewString()
	require.NoError(t, repos.Session.Create(context.Background(), spec.NewSession{Token: token, UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}))
	return token
}

func CreateCategory(t *testing.T, repos *repository.Repositories, createdBy uuid.UUID, name string) uuid.UUID {
	t.Helper()

	id, err := repos.Category.CreateMedia(context.Background(), spec.NewMediaCategory{MediaType: "anime", Name: name, CreatedBy: createdBy})
	require.NoError(t, err)

	return id
}

func CreateCharacter(t *testing.T, repos *repository.Repositories, categoryID, createdBy uuid.UUID, name string) uuid.UUID {
	t.Helper()

	id, err := repos.Category.CreateCharacter(context.Background(), spec.NewCharacter{
		CategoryID: categoryID,
		Name:       name,
		Status:     model.ReviewStatusUnreviewed,
		CreatedBy:  createdBy,
	})
	require.NoError(t, err)

	return id
}

func PublishedFanfic(authorID uuid.UUID, title string, relations spec.FanficRelations) spec.NewFanfic {
	return spec.NewFanfic{
		UserID: authorID,
		FanficFields: spec.FanficFields{
			Title:      title,
			Rating:     "general",
			Language:   "en",
			Status:     "in_progress",
			Visibility: "public",
		},
		Relations: relations,
	}
}

func CreateFanfic(t *testing.T, repos *repository.Repositories, s spec.NewFanfic) uuid.UUID {
	t.Helper()

	id, err := repos.Fanfic.CreateWithDetails(context.Background(), s)
	require.NoError(t, err)

	return id
}
