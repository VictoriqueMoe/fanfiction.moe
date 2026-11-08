package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dao/dynamicsql"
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
		FindListedFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (*model.ExternalFandomRow, error)
		ListHandAddedFandoms(ctx context.Context, names []string, tx ...*sql.Tx) ([]uuid.UUID, error)
		ListFoldableFandoms(ctx context.Context, tx ...*sql.Tx) ([]spec.CategoryMerge, error)
		InsertListedFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (uuid.UUID, error)
		ReviewListedFandom(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		AddListedAliases(ctx context.Context, s spec.ExternalAliases, tx ...*sql.Tx) error
		UpdateUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		RenameUniverse(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error
		ListUniverses(ctx context.Context, s spec.UniversePage, tx ...*sql.Tx) ([]model.UniverseSummaryRow, int, error)
		AddAlias(ctx context.Context, categoryID uuid.UUID, alias string, tx ...*sql.Tx) error
		MoveAliases(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		ListMergedInto(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		MarkMerged(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		ListUnreviewedMedia(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCategoryRow, int, error)
		ListSimilarMedia(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error)
		ApproveMedia(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		UpdateMediaName(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) (bool, error)
		SetMediaType(ctx context.Context, s spec.CategoryMediaTypeChange, tx ...*sql.Tx) (bool, error)
		Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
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

func (r *categoryDAO) ListMergedInto(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListCategoriesMergedInto(ctx, &id)
	if err != nil {
		return nil, fmt.Errorf("list categories merged into %s: %w", id, err)
	}

	return ids, nil
}

func (r *categoryDAO) ListHandAddedFandoms(ctx context.Context, names []string, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListHandAddedFandoms(ctx, names)
	if err != nil {
		return nil, fmt.Errorf("list hand-added fandoms by name: %w", err)
	}

	return ids, nil
}

func (r *categoryDAO) ListFoldableFandoms(ctx context.Context, tx ...*sql.Tx) ([]spec.CategoryMerge, error) {
	rows, err := genQueries(r.db, tx).ListFoldableFandoms(ctx)
	if err != nil {
		return nil, fmt.Errorf("list foldable fandoms: %w", err)
	}

	folds := make([]spec.CategoryMerge, 0, len(rows))
	for _, row := range rows {
		folds = append(folds, spec.CategoryMerge{SourceID: row.SourceID, TargetID: row.TargetID})
	}

	return folds, nil
}

func (r *categoryDAO) CreateMedia(ctx context.Context, s spec.NewMediaCategory, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateMediaCategory(ctx, sqlcgen.CreateMediaCategoryParams{
		MediaType:     sql.NullString{String: s.MediaType, Valid: true},
		Name:          s.Name,
		CreatedBy:     &s.CreatedBy,
		DifferentWork: s.DifferentWork,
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

func (r *categoryDAO) FindListedFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (*model.ExternalFandomRow, error) {
	row, err := genQueries(r.db, tx).FindListedFandom(ctx, sqlcgen.FindListedFandomParams{MediaType: s.MediaType, Name: s.Name})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find listed fandom: %w", err)
	}

	return &model.ExternalFandomRow{ID: row.ID, FromExternal: row.FromExternal}, nil
}

func (r *categoryDAO) InsertListedFandom(ctx context.Context, s spec.ExternalName, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).InsertListedFandom(ctx, sqlcgen.InsertListedFandomParams{MediaType: s.MediaType, Name: s.Name})
	if isUniqueViolation(err) {
		return uuid.Nil, fmt.Errorf("insert listed fandom %q: %w", s.Name, daoerr.ErrConflict)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert listed fandom: %w", err)
	}

	return id, nil
}

func (r *categoryDAO) ReviewListedFandom(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).ReviewListedFandom(ctx, id); err != nil {
		return fmt.Errorf("review listed fandom: %w", err)
	}

	return nil
}

func (r *categoryDAO) AddListedAliases(ctx context.Context, s spec.ExternalAliases, tx ...*sql.Tx) error {
	if len(s.Aliases) == 0 {
		return nil
	}

	if err := genQueries(r.db, tx).AddListedFandomAliases(ctx, sqlcgen.AddListedFandomAliasesParams{CategoryID: s.CategoryID, Aliases: s.Aliases}); err != nil {
		return fmt.Errorf("add listed fandom aliases: %w", err)
	}

	return nil
}

func (r *categoryDAO) UpdateUniverseDetails(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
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

func (r *categoryDAO) RenameUniverse(ctx context.Context, s spec.UniverseDetails, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RenameUniverseCategory(ctx, sqlcgen.RenameUniverseCategoryParams{CategoryID: s.CategoryID, Name: s.Name}); err != nil {
		return fmt.Errorf("rename universe: %w", err)
	}

	return nil
}

func (r *categoryDAO) ListUniverses(ctx context.Context, s spec.UniversePage, tx ...*sql.Tx) ([]model.UniverseSummaryRow, int, error) {
	page := bounds.NewPage(s.Limit, s.Offset)
	rows, err := genQueries(r.db, tx).ListUniverses(ctx, sqlcgen.ListUniversesParams{
		OwnerID:      s.OwnerID,
		SignedIn:     s.SignedIn,
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
		RowLimit:     int32(page.Limit()),
		RowOffset:    int32(page.Offset()),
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

func (r *categoryDAO) AddAlias(ctx context.Context, categoryID uuid.UUID, alias string, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddCategoryAlias(ctx, sqlcgen.AddCategoryAliasParams{CategoryID: categoryID, Alias: alias}); err != nil {
		return fmt.Errorf("add alias to category %s: %w", categoryID, err)
	}

	return nil
}

func (r *categoryDAO) MoveAliases(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MoveCategoryAliases(ctx, sqlcgen.MoveCategoryAliasesParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("move category aliases: %w", err)
	}

	return nil
}

func (r *categoryDAO) MarkMerged(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MarkCategoryMerged(ctx, sqlcgen.MarkCategoryMergedParams{TargetID: &s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("mark category merged: %w", err)
	}

	return nil
}

func (r *categoryDAO) ListUnreviewedMedia(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCategoryRow, int, error) {
	queries := genQueries(r.db, tx)

	prefix := dynamicsql.PrefixQuery(s.Search)

	total, err := queries.CountUnreviewedMediaCategories(ctx, sqlcgen.CountUnreviewedMediaCategoriesParams{Search: s.Search, SearchPrefix: prefix})
	if err != nil {
		return nil, 0, fmt.Errorf("count unreviewed categories: %w", err)
	}

	rows, err := queries.ListUnreviewedMediaCategories(ctx, sqlcgen.ListUnreviewedMediaCategoriesParams{Search: s.Search, SearchPrefix: prefix, RowLimit: int32(s.Limit), RowOffset: int32(s.Offset)})
	if err != nil {
		return nil, 0, fmt.Errorf("list unreviewed categories: %w", err)
	}

	out := make([]model.WranglingCategoryRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.WranglingCategoryRow{
			ID:                row.ID,
			Name:              row.Name,
			MediaType:         row.MediaType,
			CreatedAt:         row.CreatedAt,
			CreatedByUsername: row.CreatedByUsername,
			StoryCount:        int(row.StoryCount),
		})
	}

	return out, int(total), nil
}

func (r *categoryDAO) ListSimilarMedia(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error) {
	if len(ids) == 0 {
		return map[uuid.UUID][]model.SimilarNameRow{}, nil
	}

	rows, err := genQueries(r.db, tx).ListSimilarMediaCategories(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list similar categories: %w", err)
	}

	similar := make(map[uuid.UUID][]model.SimilarNameRow, len(ids))
	for _, row := range rows {
		similar[row.SourceID] = append(similar[row.SourceID], model.SimilarNameRow{ID: row.ID, Name: row.Name, MediaType: row.MediaType})
	}

	return similar, nil
}

func (r *categoryDAO) ApproveMedia(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).ApproveMediaCategory(ctx, id)
	if err != nil {
		return false, fmt.Errorf("approve category: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) UpdateMediaName(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).RenameMediaCategory(ctx, sqlcgen.RenameMediaCategoryParams{Name: s.Name, ID: s.ID})
	if isUniqueViolation(err) {
		return false, fmt.Errorf("rename category: %w", daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("rename category: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) SetMediaType(ctx context.Context, s spec.CategoryMediaTypeChange, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).SetCategoryMediaType(ctx, sqlcgen.SetCategoryMediaTypeParams{
		MediaType: sql.NullString{String: s.MediaType, Valid: true},
		ID:        s.ID,
	})
	if isUniqueViolation(err) {
		return false, fmt.Errorf("set media type: %w", daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("set media type: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteCategory(ctx, id); err != nil {
		return fmt.Errorf("delete category %s: %w", id, err)
	}

	return nil
}
