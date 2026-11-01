package repository

import (
	"database/sql"
)

type (
	Repositories struct {
		db       *sql.DB
		Settings SettingsRepository
	}
)

func (r *Repositories) DB() *sql.DB {
	return r.db
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{db: db}
}
