package dao

import (
	"context"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model/spec"
)

type (
	viewQuerier interface {
		Record(ctx context.Context, q *sqlcgen.Queries, s spec.ViewRecord) (int64, error)
	}

	ownedQuerier interface {
		Delete(ctx context.Context, q *sqlcgen.Queries, s spec.OwnedDeletion) (int64, error)
		DeleteAsAdmin(ctx context.Context, q *sqlcgen.Queries, id uuid.UUID) error
		AuthorID(ctx context.Context, q *sqlcgen.Queries, id uuid.UUID) (uuid.UUID, error)
		IncrementViewCount(ctx context.Context, q *sqlcgen.Queries, id uuid.UUID) error
	}
)
