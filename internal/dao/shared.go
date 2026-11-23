package dao

import (
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

type (
	sqlcSource struct {
		db *sql.DB
	}
)

func newSQLCSource(db *sql.DB) sqlcSource {
	return sqlcSource{db: db}
}

func (s sqlcSource) queries(tx []*sql.Tx) *sqlcgen.Queries {
	return genQueries(s.db, tx)
}

func orEmpty[T any](values []T) []T {
	if values == nil {
		return []T{}
	}

	return values
}

func joinUUIDs(ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}

	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, id.String())
	}

	return strings.Join(parts, ",")
}

func nullTimeToStringPtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}

	return new(nt.Time.UTC().Format(time.RFC3339))
}

func nullableTime(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}

	return new(value.Time)
}

func smallInts(values []int) []int16 {
	out := make([]int16, 0, len(values))
	for _, value := range values {
		out = append(out, int16(value))
	}

	return out
}

func chainArrays(refs []model.ExternalRef) ([]string, []string) {
	kinds := make([]string, 0, len(refs))
	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		kinds = append(kinds, string(ref.Kind))
		ids = append(ids, ref.ExternalID)
	}

	return kinds, ids
}

func clampInt32(value int) int32 {
	clamped := min(max(value, 0), math.MaxInt32)

	return int32(clamped)
}

func isUniqueViolation(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)

	return ok && pgErr.Code == uniqueViolation
}

func isForeignKeyViolation(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)

	return ok && pgErr.Code == foreignKeyViolation
}
