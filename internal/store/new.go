package store

import (
	"database/sql"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/repository"
)

func New(db *sql.DB, c *cache.Manager) *repository.Repositories {
	repos := repository.NewRepositories(db)

	repos.User = repository.NewUserRepo(dao.NewUser(db))
	repos.Settings = repository.NewSettingsRepo(db, dao.NewSettings(db), c)

	return repos
}
