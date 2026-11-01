package dao

import (
	"database/sql"
)

func NewUser(db *sql.DB) UserDAO { return &userDAO{db: db} }

func NewSettings(db *sql.DB) SettingsDAO { return &settingsDAO{db: db} }
