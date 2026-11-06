package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	CharacterDAO interface {
		ListByCategories(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error)
		GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CharacterRow, error)
		ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error)
		Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error)
		NameTaken(ctx context.Context, categoryID uuid.UUID, name string, tx ...*sql.Tx) (bool, error)
		Create(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error)
		FindByName(ctx context.Context, s spec.CharacterNameLookup, tx ...*sql.Tx) (uuid.UUID, error)
	}

	characterDAO struct {
		db *sql.DB
	}

	characterJoinRow = sqlcgen.GetCharacterRow
)

func toCharacterRow(row characterJoinRow) model.CharacterRow {
	return model.CharacterRow{
		ID:                row.ID,
		CategoryID:        row.CategoryID,
		Name:              row.Name,
		IsOriginal:        row.IsOriginal,
		OwnerID:           row.OwnerID,
		OwnerUsername:     row.OwnerUsername,
		Status:            row.Status,
		MergedInto:        row.MergedInto,
		Description:       row.Description,
		ImageURL:          row.ImageUrl,
		ImageThumbnailURL: row.ImageThumbnailUrl,
		IsOpen:            row.IsOpen,
	}
}

func (r *characterDAO) ListByCategories(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error) {
	if len(categoryIDs) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).ListCharactersByCategory(ctx, categoryIDs)
	if err != nil {
		return nil, fmt.Errorf("list characters: %w", err)
	}

	characters := make([]model.CharacterRow, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, model.CharacterRow{
			ID:                row.ID,
			CategoryID:        row.CategoryID,
			Name:              row.Name,
			IsOriginal:        row.IsOriginal,
			OwnerID:           row.OwnerID,
			OwnerUsername:     row.OwnerUsername,
			Status:            row.Status,
			Description:       row.Description,
			ImageURL:          row.ImageUrl,
			ImageThumbnailURL: row.ImageThumbnailUrl,
			IsOpen:            row.IsOpen,
		})
	}

	return characters, nil
}

func (r *characterDAO) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CharacterRow, error) {
	row, err := genQueries(r.db, tx).GetCharacter(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get character: %w", err)
	}

	return new(toCharacterRow(row)), nil
}

func (r *characterDAO) ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).ListCharactersByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list characters by id: %w", err)
	}

	characters := make([]model.CharacterRow, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, toCharacterRow(characterJoinRow(row)))
	}

	return characters, nil
}

func (r *characterDAO) Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error) {
	aliases := map[uuid.UUID][]string{}
	if len(ids) == 0 {
		return aliases, nil
	}

	rows, err := genQueries(r.db, tx).ListCharacterAliases(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list character aliases: %w", err)
	}

	for _, row := range rows {
		aliases[row.CharacterID] = append(aliases[row.CharacterID], row.Alias)
	}

	return aliases, nil
}

func (r *characterDAO) NameTaken(ctx context.Context, categoryID uuid.UUID, name string, tx ...*sql.Tx) (bool, error) {
	taken, err := genQueries(r.db, tx).CharacterNameTaken(ctx, sqlcgen.CharacterNameTakenParams{CategoryID: categoryID, Name: name})
	if err != nil {
		return false, fmt.Errorf("character name taken: %w", err)
	}

	return taken, nil
}

func (r *characterDAO) Create(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateCharacter(ctx, sqlcgen.CreateCharacterParams{
		CategoryID: s.CategoryID,
		Name:       s.Name,
		IsOriginal: s.IsOriginal,
		OwnerID:    s.OwnerID,
		Status:     s.Status,
		CreatedBy:  &s.CreatedBy,
	})
	if isUniqueViolation(err) {
		return uuid.Nil, fmt.Errorf("create character %q: %w", s.Name, daoerr.ErrConflict)
	}
	if isForeignKeyViolation(err) {
		return uuid.Nil, fmt.Errorf("create character in category %s: %w", s.CategoryID, daoerr.ErrNotFound)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("create character: %w", err)
	}

	return id, nil
}

func (r *characterDAO) FindByName(ctx context.Context, s spec.CharacterNameLookup, tx ...*sql.Tx) (uuid.UUID, error) {
	if len(s.CategoryIDs) == 0 {
		return uuid.Nil, nil
	}

	id, err := genQueries(r.db, tx).FindCharacterByName(ctx, sqlcgen.FindCharacterByNameParams{CategoryIds: s.CategoryIDs, Name: s.Name})
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("find character by name: %w", err)
	}

	return id, nil
}
