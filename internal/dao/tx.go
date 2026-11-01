package dao

import (
	"database/sql"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/db"
)

func genQueries(handle *sql.DB, tx []*sql.Tx) *sqlcgen.Queries {
	return sqlcgen.New(db.TxOrDB(handle, tx))
}
