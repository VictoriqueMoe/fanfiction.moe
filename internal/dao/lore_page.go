package dao

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	LorePageDAO interface {
		ListLorePages(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.LorePageSummary, error)
		GetLorePage(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.LorePage, error)
		CreateLorePage(ctx context.Context, s spec.NewLorePage, tx ...*sql.Tx) (uuid.UUID, error)
		UpdateLorePage(ctx context.Context, s spec.LorePageUpdate, tx ...*sql.Tx) error
		DeleteLorePage(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		RenumberLorePages(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error
		SetLorePagePosition(ctx context.Context, categoryID, pageID uuid.UUID, position int, tx ...*sql.Tx) error
	}

	lorePageDAO struct {
		db *sql.DB
	}
)

func (r *lorePageDAO) ListLorePages(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.LorePageSummary, error) {
	rows, err := genQueries(r.db, tx).ListLorePages(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("list lore pages: %w", err)
	}

	pages := make([]model.LorePageSummary, 0, len(rows))
	for _, row := range rows {
		pages = append(pages, model.LorePageSummary{ID: row.ID, Title: row.Title, Position: int(row.Position), UpdatedAt: row.UpdatedAt})
	}

	return pages, nil
}

func (r *lorePageDAO) GetLorePage(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.LorePage, error) {
	row, err := genQueries(r.db, tx).GetLorePage(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, daoerr.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get lore page: %w", err)
	}

	var previous, next *model.LorePageSummary
	if err := json.Unmarshal(row.Previous, &previous); err != nil {
		return nil, fmt.Errorf("read the page before lore page %s: %w", id, err)
	}

	if err := json.Unmarshal(row.Next, &next); err != nil {
		return nil, fmt.Errorf("read the page after lore page %s: %w", id, err)
	}

	return &model.LorePage{
		ID:           row.ID,
		CategoryID:   row.CategoryID,
		Title:        row.Title,
		Body:         row.Body,
		Position:     int(row.Position),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
		UniverseName: row.UniverseName,
		OwnerID:      row.OwnerID,
		Previous:     previous,
		Next:         next,
	}, nil
}

func (r *lorePageDAO) CreateLorePage(ctx context.Context, s spec.NewLorePage, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateLorePage(ctx, sqlcgen.CreateLorePageParams{CategoryID: s.CategoryID, Title: s.Title, Body: s.Body})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create lore page: %w", err)
	}

	return id, nil
}

func (r *lorePageDAO) UpdateLorePage(ctx context.Context, s spec.LorePageUpdate, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateLorePage(ctx, sqlcgen.UpdateLorePageParams{ID: s.ID, Title: s.Title, Body: s.Body})
	if err != nil {
		return fmt.Errorf("update lore page: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update lore page %s: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *lorePageDAO) DeleteLorePage(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	deleted, err := genQueries(r.db, tx).DeleteLorePage(ctx, id)
	if err != nil {
		return fmt.Errorf("delete lore page: %w", err)
	}

	if deleted == 0 {
		return fmt.Errorf("delete lore page %s: %w", id, daoerr.ErrNotFound)
	}

	return nil
}

func (r *lorePageDAO) RenumberLorePages(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RenumberLorePages(ctx, categoryID); err != nil {
		return fmt.Errorf("renumber lore pages: %w", err)
	}

	return nil
}

func (r *lorePageDAO) SetLorePagePosition(ctx context.Context, categoryID, pageID uuid.UUID, position int, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetLorePagePosition(ctx, sqlcgen.SetLorePagePositionParams{CategoryID: categoryID, ID: pageID, Position: int32(position)})
	if err != nil {
		return fmt.Errorf("move lore page: %w", err)
	}

	return nil
}
