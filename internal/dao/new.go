package dao

import (
	"database/sql"
)

func NewSettings(db *sql.DB) SettingsDAO { return &settingsDAO{db: db} }
