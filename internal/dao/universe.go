package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	UniverseDAO interface {
		UpdateDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		Rename(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		List(ctx context.Context, s spec.UniversePage, tx ...*sql.Tx) ([]model.UniverseSummaryRow, int, error)

		ListLorePages(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.LorePageSummaryRow, error)
		GetLorePage(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.LorePageRow, error)
		CreateLorePage(ctx context.Context, s spec.NewLorePage, tx ...*sql.Tx) (uuid.UUID, error)
		UpdateLorePage(ctx context.Context, s spec.LorePageUpdate, tx ...*sql.Tx) error
		DeleteLorePage(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		RenumberLorePages(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error
		SetLorePagePosition(ctx context.Context, categoryID, pageID uuid.UUID, position int, tx ...*sql.Tx) error

		UpdateCharacterProfile(ctx context.Context, s spec.CharacterProfile, tx ...*sql.Tx) error
		SetCharacterImage(ctx context.Context, s spec.CharacterImage, tx ...*sql.Tx) error
		GetCharacterBackstory(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (string, error)
		ListCharacterRelationships(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRelationshipRow, error)
		DeleteCharacterRelationships(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		AddCharacterRelationship(ctx context.Context, characterID uuid.UUID, s spec.CharacterRelationship, tx ...*sql.Tx) error
	}

	universeDAO struct {
		db *sql.DB
	}
)

func (r *universeDAO) UpdateDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateUniverseDetails(ctx, sqlcgen.UpdateUniverseDetailsParams{
		CategoryID: s.CategoryID,
		Tagline:    s.Tagline,
		Overview:   s.Overview,
		IsOpen:     s.IsOpen,
	})
	if err != nil {
		return fmt.Errorf("update universe: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update universe %s: %w", s.CategoryID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *universeDAO) Rename(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RenameUniverseCategory(ctx, sqlcgen.RenameUniverseCategoryParams{CategoryID: s.CategoryID, Name: s.Name}); err != nil {
		return fmt.Errorf("rename universe: %w", err)
	}

	return nil
}

func (r *universeDAO) List(ctx context.Context, s spec.UniversePage, tx ...*sql.Tx) ([]model.UniverseSummaryRow, int, error) {
	page := bounds.NewPage(s.Limit, s.Offset)
	rows, err := genQueries(r.db, tx).ListUniverses(ctx, sqlcgen.ListUniversesParams{
		OwnerID:   s.OwnerID,
		SignedIn:  s.SignedIn,
		RowLimit:  int32(page.Limit()),
		RowOffset: int32(page.Offset()),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list universes: %w", err)
	}

	total := 0
	universes := make([]model.UniverseSummaryRow, 0, len(rows))
	for _, row := range rows {
		total = int(row.Total)
		universes = append(universes, model.UniverseSummaryRow{
			ID:               row.ID,
			Name:             row.Name,
			Tagline:          row.Tagline,
			OwnerID:          row.OwnerID,
			OwnerUsername:    row.OwnerUsername,
			OwnerDisplayName: row.OwnerDisplayName,
			StoryCount:       int(row.StoryCount),
			CharacterCount:   int(row.CharacterCount),
		})
	}

	return universes, total, nil
}

func (r *universeDAO) ListLorePages(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.LorePageSummaryRow, error) {
	rows, err := genQueries(r.db, tx).ListLorePages(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("list lore pages: %w", err)
	}

	pages := make([]model.LorePageSummaryRow, 0, len(rows))
	for _, row := range rows {
		pages = append(pages, model.LorePageSummaryRow{ID: row.ID, Title: row.Title, Position: int(row.Position), UpdatedAt: row.UpdatedAt})
	}

	return pages, nil
}

func (r *universeDAO) GetLorePage(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.LorePageRow, error) {
	row, err := genQueries(r.db, tx).GetLorePage(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, daoerr.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get lore page: %w", err)
	}

	return &model.LorePageRow{
		ID:           row.ID,
		CategoryID:   row.CategoryID,
		Title:        row.Title,
		Body:         row.Body,
		Position:     int(row.Position),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
		UniverseName: row.UniverseName,
		OwnerID:      row.OwnerID,
	}, nil
}

func (r *universeDAO) CreateLorePage(ctx context.Context, s spec.NewLorePage, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateLorePage(ctx, sqlcgen.CreateLorePageParams{CategoryID: s.CategoryID, Title: s.Title, Body: s.Body})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create lore page: %w", err)
	}

	return id, nil
}

func (r *universeDAO) UpdateLorePage(ctx context.Context, s spec.LorePageUpdate, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateLorePage(ctx, sqlcgen.UpdateLorePageParams{ID: s.ID, Title: s.Title, Body: s.Body})
	if err != nil {
		return fmt.Errorf("update lore page: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update lore page %s: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *universeDAO) DeleteLorePage(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	deleted, err := genQueries(r.db, tx).DeleteLorePage(ctx, id)
	if err != nil {
		return fmt.Errorf("delete lore page: %w", err)
	}

	if deleted == 0 {
		return fmt.Errorf("delete lore page %s: %w", id, daoerr.ErrNotFound)
	}

	return nil
}

func (r *universeDAO) RenumberLorePages(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RenumberLorePages(ctx, categoryID); err != nil {
		return fmt.Errorf("renumber lore pages: %w", err)
	}

	return nil
}

func (r *universeDAO) SetLorePagePosition(ctx context.Context, categoryID, pageID uuid.UUID, position int, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetLorePagePosition(ctx, sqlcgen.SetLorePagePositionParams{CategoryID: categoryID, ID: pageID, Position: int32(position)})
	if err != nil {
		return fmt.Errorf("move lore page: %w", err)
	}

	return nil
}

func (r *universeDAO) UpdateCharacterProfile(ctx context.Context, s spec.CharacterProfile, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateCharacterProfile(ctx, sqlcgen.UpdateCharacterProfileParams{
		ID:          s.ID,
		Description: s.Description,
		Backstory:   s.Backstory,
		IsOpen:      s.IsOpen,
	})
	if err != nil {
		return fmt.Errorf("update character profile: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update character profile %s: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *universeDAO) SetCharacterImage(ctx context.Context, s spec.CharacterImage, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetCharacterImage(ctx, sqlcgen.SetCharacterImageParams{ID: s.ID, ImageUrl: s.ImageURL, ImageThumbnailUrl: s.ThumbnailURL})
	if err != nil {
		return fmt.Errorf("set character picture: %w", err)
	}

	return nil
}

func (r *universeDAO) GetCharacterBackstory(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (string, error) {
	backstory, err := genQueries(r.db, tx).GetCharacterBackstory(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", daoerr.ErrNotFound
	}

	if err != nil {
		return "", fmt.Errorf("get character backstory: %w", err)
	}

	return backstory, nil
}

func (r *universeDAO) ListCharacterRelationships(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRelationshipRow, error) {
	rows, err := genQueries(r.db, tx).ListCharacterRelationships(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list character relationships: %w", err)
	}

	relationships := make([]model.CharacterRelationshipRow, 0, len(rows))
	for _, row := range rows {
		relationships = append(relationships, model.CharacterRelationshipRow{
			CharacterID:   row.CharacterID,
			RelatedID:     row.RelatedID,
			Label:         row.Label,
			CharacterName: row.CharacterName,
			RelatedName:   row.RelatedName,
		})
	}

	return relationships, nil
}

func (r *universeDAO) DeleteCharacterRelationships(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteCharacterRelationships(ctx, id); err != nil {
		return fmt.Errorf("clear character relationships: %w", err)
	}

	return nil
}

func (r *universeDAO) AddCharacterRelationship(ctx context.Context, characterID uuid.UUID, s spec.CharacterRelationship, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).AddCharacterRelationship(ctx, sqlcgen.AddCharacterRelationshipParams{
		CharacterID: characterID,
		RelatedID:   s.RelatedID,
		Label:       s.Label,
	})
	if err != nil {
		return fmt.Errorf("add character relationship: %w", err)
	}

	return nil
}
