package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	CatalogueDAO interface {
		SeedVersion(ctx context.Context, mediaType string, tx ...*sql.Tx) (int, error)
		SetSeedVersion(ctx context.Context, s spec.SeedVersion, tx ...*sql.Tx) error
		UpsertSeedFandom(ctx context.Context, s spec.SeedFandomName, tx ...*sql.Tx) (uuid.UUID, error)
		AddSeedFandomAliases(ctx context.Context, s spec.SeedAliases, tx ...*sql.Tx) error
		UpsertSeedCharacters(ctx context.Context, s spec.SeedCharacterNames, tx ...*sql.Tx) ([]model.SeededCharacter, error)
		AddSeedCharacterAliases(ctx context.Context, s spec.SeedCharacterAliases, tx ...*sql.Tx) error
	}

	catalogueDAO struct {
		db *sql.DB
	}
)

func (r *catalogueDAO) SeedVersion(ctx context.Context, mediaType string, tx ...*sql.Tx) (int, error) {
	version, err := genQueries(r.db, tx).GetCatalogueSeedVersion(ctx, mediaType)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("get catalogue seed version: %w", err)
	}

	return int(version), nil
}

func (r *catalogueDAO) SetSeedVersion(ctx context.Context, s spec.SeedVersion, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).SetCatalogueSeedVersion(ctx, sqlcgen.SetCatalogueSeedVersionParams{MediaType: s.MediaType, Version: int32(s.Version)}); err != nil {
		return fmt.Errorf("set catalogue seed version: %w", err)
	}

	return nil
}

func (r *catalogueDAO) UpsertSeedFandom(ctx context.Context, s spec.SeedFandomName, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).UpsertSeedFandom(ctx, sqlcgen.UpsertSeedFandomParams{MediaType: s.MediaType, Name: s.Name})
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert seed fandom: %w", err)
	}

	return id, nil
}

func (r *catalogueDAO) AddSeedFandomAliases(ctx context.Context, s spec.SeedAliases, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddSeedFandomAliases(ctx, sqlcgen.AddSeedFandomAliasesParams{CategoryID: s.OwnerID, Aliases: s.Aliases}); err != nil {
		return fmt.Errorf("add seed fandom aliases: %w", err)
	}

	return nil
}

func (r *catalogueDAO) UpsertSeedCharacters(ctx context.Context, s spec.SeedCharacterNames, tx ...*sql.Tx) ([]model.SeededCharacter, error) {
	rows, err := genQueries(r.db, tx).UpsertSeedCharacters(ctx, sqlcgen.UpsertSeedCharactersParams{CategoryID: s.CategoryID, Names: s.Names})
	if err != nil {
		return nil, fmt.Errorf("upsert seed characters: %w", err)
	}

	characters := make([]model.SeededCharacter, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, model.SeededCharacter{ID: row.ID, Name: row.Name})
	}

	return characters, nil
}

func (r *catalogueDAO) AddSeedCharacterAliases(ctx context.Context, s spec.SeedCharacterAliases, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddSeedCharacterAliases(ctx, sqlcgen.AddSeedCharacterAliasesParams{CharacterIds: s.CharacterIDs, Aliases: s.Aliases}); err != nil {
		return fmt.Errorf("add seed character aliases: %w", err)
	}

	return nil
}
