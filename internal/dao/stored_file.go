package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	StoredFileDAO interface {
		Get(ctx context.Context, s spec.StoredFileKey, tx ...*sql.Tx) (*model.StoredFileRow, error)
		Upsert(ctx context.Context, s spec.NewStoredFile, tx ...*sql.Tx) error
		DeleteAt(ctx context.Context, s spec.StoredFileLocations, tx ...*sql.Tx) ([]string, error)
		ListByKeys(ctx context.Context, s spec.StoredFileKeys, tx ...*sql.Tx) ([]model.StoredFileRow, error)
		ListByPrefix(ctx context.Context, s spec.StoredFilePrefix, tx ...*sql.Tx) ([]model.StoredFileRow, error)
	}

	storedFileDAO struct {
		db *sql.DB
	}
)

func toStoredFileRow(row sqlcgen.StoredFile) model.StoredFileRow {
	return model.StoredFileRow{
		Key:       row.Key,
		Backend:   config.StorageBackend(row.Backend),
		Location:  row.Location,
		Size:      row.Size,
		CreatedAt: row.CreatedAt,
	}
}

func (r *storedFileDAO) Get(ctx context.Context, s spec.StoredFileKey, tx ...*sql.Tx) (*model.StoredFileRow, error) {
	row, err := genQueries(r.db, tx).GetStoredFile(ctx, s.Key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get stored file %s: %w", s.Key, err)
	}

	return new(toStoredFileRow(row)), nil
}

func (r *storedFileDAO) Upsert(ctx context.Context, s spec.NewStoredFile, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).UpsertStoredFile(ctx, sqlcgen.UpsertStoredFileParams{
		Key:      s.Key,
		Backend:  sqlcgen.StorageBackend(s.Backend),
		Location: s.Location,
		Size:     s.Size,
	})
	if err != nil {
		return fmt.Errorf("upsert stored file %s: %w", s.Key, err)
	}

	return nil
}

func (r *storedFileDAO) DeleteAt(ctx context.Context, s spec.StoredFileLocations, tx ...*sql.Tx) ([]string, error) {
	if len(s.Keys) != len(s.Locations) {
		return nil, fmt.Errorf("delete stored files: %d keys and %d locations", len(s.Keys), len(s.Locations))
	}

	if len(s.Keys) == 0 {
		return nil, nil
	}

	deleted, err := genQueries(r.db, tx).DeleteStoredFilesAt(ctx, sqlcgen.DeleteStoredFilesAtParams{
		Backend:   sqlcgen.StorageBackend(s.Backend),
		Keys:      s.Keys,
		Locations: s.Locations,
	})
	if err != nil {
		return nil, fmt.Errorf("delete stored files on %s: %w", s.Backend, err)
	}

	return deleted, nil
}

func (r *storedFileDAO) ListByKeys(ctx context.Context, s spec.StoredFileKeys, tx ...*sql.Tx) ([]model.StoredFileRow, error) {
	if len(s.Keys) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).ListStoredFilesByKeys(ctx, s.Keys)
	if err != nil {
		return nil, fmt.Errorf("list stored files by keys: %w", err)
	}

	result := make([]model.StoredFileRow, 0, len(rows))
	for _, row := range rows {
		result = append(result, toStoredFileRow(row))
	}

	return result, nil
}

func (r *storedFileDAO) ListByPrefix(ctx context.Context, s spec.StoredFilePrefix, tx ...*sql.Tx) ([]model.StoredFileRow, error) {
	rows, err := genQueries(r.db, tx).ListStoredFilesByPrefix(ctx, s.Prefix)
	if err != nil {
		return nil, fmt.Errorf("list stored files by prefix %q: %w", s.Prefix, err)
	}

	result := make([]model.StoredFileRow, 0, len(rows))
	for _, row := range rows {
		result = append(result, toStoredFileRow(row))
	}

	return result, nil
}
