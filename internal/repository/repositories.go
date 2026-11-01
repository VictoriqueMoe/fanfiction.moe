package repository

import (
	"database/sql"
)

type (
	Repositories struct {
		db       *sql.DB
		User     UserRepository
		Settings SettingsRepository
	}
)

func (r *Repositories) DB() *sql.DB {
	return r.db
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{db: db}
}
