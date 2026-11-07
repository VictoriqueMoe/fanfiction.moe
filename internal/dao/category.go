package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	CategoryDAO interface {
		CountSitemap(ctx context.Context, tx ...*sql.Tx) (int, error)
		ListSitemap(ctx context.Context, limit, offset int, tx ...*sql.Tx) ([]model.SitemapCategory, error)
		ListMediaTypes(ctx context.Context, signedIn bool, tx ...*sql.Tx) ([]model.MediaTypeRow, error)
		CountUniverses(ctx context.Context, signedIn bool, tx ...*sql.Tx) (model.MediaTypeRow, error)
		GetMediaType(ctx context.Context, slug string, tx ...*sql.Tx) (*model.MediaTypeRow, error)
		ListByMediaType(ctx context.Context, s spec.MediaCategoryListing, tx ...*sql.Tx) ([]model.CategorySummaryRow, error)
		GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CategoryRow, error)
		ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CategoryRow, error)
		Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error)
		MediaNameTaken(ctx context.Context, mediaType, name string, tx ...*sql.Tx) (bool, error)
		CreateMedia(ctx context.Context, s spec.NewMediaCategory, tx ...*sql.Tx) (uuid.UUID, error)
		CreateUniverse(ctx context.Context, s spec.NewUniverse, tx ...*sql.Tx) (uuid.UUID, error)
		ListUniversesByOwner(ctx context.Context, ownerID uuid.UUID, tx ...*sql.Tx) ([]model.FanficCategoryRow, error)
		FindMediaByName(ctx context.Context, s spec.CategoryNameLookup, tx ...*sql.Tx) (uuid.UUID, error)
	}

	categoryDAO struct {
		db *sql.DB
	}

	categoryJoinRow = sqlcgen.GetCategoryRow
)

func nullString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}

	return new(value.String)
}

func toCategoryRow(row categoryJoinRow) model.CategoryRow {
	return model.CategoryRow{
		ID:                    row.ID,
		Kind:                  row.Kind,
		MediaType:             nullString(row.MediaType),
		UniverseID:            row.UniverseID,
		Name:                  row.Name,
		Status:                row.Status,
		MergedInto:            row.MergedInto,
		UniverseOwnerID:       row.UniverseOwnerID,
		UniverseOwnerUsername: row.UniverseOwnerUsername,
		UniverseOverview:      row.UniverseOverview,
		UniverseTagline:       row.UniverseTagline,
		UniverseIsOpen:        row.UniverseIsOpen,
		FromExternal:          row.FromExternal,
		ExternalLoading:       row.ExternalLoading,
	}
}

func (r *categoryDAO) ListMediaTypes(ctx context.Context, signedIn bool, tx ...*sql.Tx) ([]model.MediaTypeRow, error) {
	rows, err := genQueries(r.db, tx).ListMediaTypes(ctx, signedIn)
	if err != nil {
		return nil, fmt.Errorf("list media types: %w", err)
	}

	types := make([]model.MediaTypeRow, 0, len(rows))
	for _, row := range rows {
		types = append(types, model.MediaTypeRow{
			Slug:          row.Slug,
			Name:          row.Name,
			CategoryCount: int(row.CategoryCount),
			StoryCount:    int(row.StoryCount),
		})
	}

	return types, nil
}

func (r *categoryDAO) CountUniverses(ctx context.Context, signedIn bool, tx ...*sql.Tx) (model.MediaTypeRow, error) {
	row, err := genQueries(r.db, tx).CountUniverseCategories(ctx, signedIn)
	if err != nil {
		return model.MediaTypeRow{}, fmt.Errorf("count universes: %w", err)
	}

	return model.MediaTypeRow{CategoryCount: int(row.CategoryCount), StoryCount: int(row.StoryCount)}, nil
}

func (r *categoryDAO) GetMediaType(ctx context.Context, slug string, tx ...*sql.Tx) (*model.MediaTypeRow, error) {
	row, err := genQueries(r.db, tx).GetMediaType(ctx, slug)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get media type: %w", err)
	}

	return &model.MediaTypeRow{Slug: row.Slug, Name: row.Name}, nil
}

func (r *categoryDAO) ListByMediaType(ctx context.Context, s spec.MediaCategoryListing, tx ...*sql.Tx) ([]model.CategorySummaryRow, error) {
	rows, err := genQueries(r.db, tx).ListCategoriesByMediaType(ctx, sqlcgen.ListCategoriesByMediaTypeParams{
		SignedIn:  s.SignedIn,
		MediaType: sql.NullString{String: s.MediaType, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("list categories by media type: %w", err)
	}

	categories := make([]model.CategorySummaryRow, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, model.CategorySummaryRow{
			ID:         row.ID,
			Name:       row.Name,
			Status:     row.Status,
			StoryCount: int(row.StoryCount),
		})
	}

	return categories, nil
}

func (r *categoryDAO) CountSitemap(ctx context.Context, tx ...*sql.Tx) (int, error) {
	count, err := genQueries(r.db, tx).CountSitemapCategories(ctx)
	if err != nil {
		return 0, fmt.Errorf("count sitemap categories: %w", err)
	}

	return int(count), nil
}

func (r *categoryDAO) ListSitemap(ctx context.Context, limit, offset int, tx ...*sql.Tx) ([]model.SitemapCategory, error) {
	rows, err := genQueries(r.db, tx).ListSitemapCategories(ctx, sqlcgen.ListSitemapCategoriesParams{RowLimit: int32(limit), RowOffset: int32(offset)})
	if err != nil {
		return nil, fmt.Errorf("list sitemap categories: %w", err)
	}

	categories := make([]model.SitemapCategory, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, model.SitemapCategory{ID: row.ID, Kind: row.Kind})
	}

	return categories, nil
}

func (r *categoryDAO) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CategoryRow, error) {
	row, err := genQueries(r.db, tx).GetCategory(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get category: %w", err)
	}

	return new(toCategoryRow(row)), nil
}

func (r *categoryDAO) ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CategoryRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).ListCategoriesByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list categories by id: %w", err)
	}

	categories := make([]model.CategoryRow, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, toCategoryRow(categoryJoinRow(row)))
	}

	return categories, nil
}

func (r *categoryDAO) Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error) {
	aliases := map[uuid.UUID][]string{}
	if len(ids) == 0 {
		return aliases, nil
	}

	rows, err := genQueries(r.db, tx).ListCategoryAliases(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list category aliases: %w", err)
	}

	for _, row := range rows {
		aliases[row.CategoryID] = append(aliases[row.CategoryID], row.Alias)
	}

	return aliases, nil
}

func (r *categoryDAO) MediaNameTaken(ctx context.Context, mediaType, name string, tx ...*sql.Tx) (bool, error) {
	taken, err := genQueries(r.db, tx).MediaCategoryNameTaken(ctx, sqlcgen.MediaCategoryNameTakenParams{MediaType: mediaType, Name: name})
	if err != nil {
		return false, fmt.Errorf("media category name taken: %w", err)
	}

	return taken, nil
}

func (r *categoryDAO) CreateMedia(ctx context.Context, s spec.NewMediaCategory, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateMediaCategory(ctx, sqlcgen.CreateMediaCategoryParams{
		MediaType: sql.NullString{String: s.MediaType, Valid: true},
		Name:      s.Name,
		CreatedBy: &s.CreatedBy,
	})
	if isUniqueViolation(err) {
		return uuid.Nil, fmt.Errorf("create category %q: %w", s.Name, daoerr.ErrConflict)
	}
	if isForeignKeyViolation(err) {
		return uuid.Nil, fmt.Errorf("create category in media type %q: %w", s.MediaType, daoerr.ErrNotFound)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("create category: %w", err)
	}

	return id, nil
}

func (r *categoryDAO) CreateUniverse(ctx context.Context, s spec.NewUniverse, tx ...*sql.Tx) (uuid.UUID, error) {
	var categoryID uuid.UUID

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		universeID, err := queries.CreateUniverse(ctx, sqlcgen.CreateUniverseParams{OwnerID: s.OwnerID, Overview: s.Overview})
		if err != nil {
			return fmt.Errorf("create universe: %w", err)
		}

		categoryID, err = queries.CreateUniverseCategory(ctx, sqlcgen.CreateUniverseCategoryParams{
			UniverseID: &universeID,
			Name:       s.Name,
			CreatedBy:  &s.OwnerID,
		})
		if err != nil {
			return fmt.Errorf("create universe category: %w", err)
		}

		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	return categoryID, nil
}

func (r *categoryDAO) ListUniversesByOwner(ctx context.Context, ownerID uuid.UUID, tx ...*sql.Tx) ([]model.FanficCategoryRow, error) {
	rows, err := genQueries(r.db, tx).ListUniverseCategoriesByOwner(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list universes by owner: %w", err)
	}

	universes := make([]model.FanficCategoryRow, 0, len(rows))
	for _, row := range rows {
		universes = append(universes, model.FanficCategoryRow{ID: row.ID, Name: row.Name, Kind: model.CategoryKindUniverse})
	}

	return universes, nil
}

func (r *categoryDAO) FindMediaByName(ctx context.Context, s spec.CategoryNameLookup, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).FindMediaCategoryByName(ctx, sqlcgen.FindMediaCategoryByNameParams{Name: s.Name, MediaType: s.MediaType})
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("find category by name: %w", err)
	}

	return id, nil
}
