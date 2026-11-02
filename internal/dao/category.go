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
		ListMediaTypes(ctx context.Context, signedIn bool, tx ...*sql.Tx) ([]model.MediaTypeRow, error)
		CountUniverses(ctx context.Context, signedIn bool, tx ...*sql.Tx) (model.MediaTypeRow, error)
		GetMediaType(ctx context.Context, slug string, tx ...*sql.Tx) (*model.MediaTypeRow, error)
		ListByMediaType(ctx context.Context, s spec.MediaCategoryListing, tx ...*sql.Tx) ([]model.CategorySummaryRow, error)
		GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CategoryRow, error)
		ListByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CategoryRow, error)
		Aliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error)
		Search(ctx context.Context, s spec.CategorySearch, tx ...*sql.Tx) ([]model.CategoryMatchRow, error)
		CreateMedia(ctx context.Context, s spec.NewMediaCategory, tx ...*sql.Tx) (uuid.UUID, error)
		CreateUniverse(ctx context.Context, s spec.NewUniverse, tx ...*sql.Tx) (uuid.UUID, error)
		ListUniversesByOwner(ctx context.Context, ownerID uuid.UUID, tx ...*sql.Tx) ([]model.FanficCategoryRow, error)
		Merge(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error

		ListCharacters(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error)
		GetCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CharacterRow, error)
		ListCharactersByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error)
		CharacterAliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error)
		SearchCharacters(ctx context.Context, s spec.CharacterSearch, tx ...*sql.Tx) ([]model.CharacterMatchRow, error)
		CreateCharacter(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error)
		MergeCharacter(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
	}

	categoryDAO struct {
		db *sql.DB
	}

	categoryJoinRow = sqlcgen.GetCategoryRow

	characterJoinRow = sqlcgen.GetCharacterRow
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
	}
}

func toCharacterRow(row characterJoinRow) model.CharacterRow {
	return model.CharacterRow{
		ID:            row.ID,
		CategoryID:    row.CategoryID,
		Name:          row.Name,
		IsOriginal:    row.IsOriginal,
		OwnerID:       row.OwnerID,
		OwnerUsername: row.OwnerUsername,
		Status:        row.Status,
		MergedInto:    row.MergedInto,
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

func (r *categoryDAO) Search(ctx context.Context, s spec.CategorySearch, tx ...*sql.Tx) ([]model.CategoryMatchRow, error) {
	rows, err := genQueries(r.db, tx).SearchCategories(ctx, sqlcgen.SearchCategoriesParams{
		RowLimit:  clampInt32(s.Limit),
		Kind:      s.Kind,
		MediaType: s.MediaType,
		Query:     s.Query,
	})
	if err != nil {
		return nil, fmt.Errorf("search categories: %w", err)
	}

	matches := make([]model.CategoryMatchRow, 0, len(rows))
	for _, row := range rows {
		matches = append(matches, model.CategoryMatchRow{
			ID:        row.ID,
			Kind:      row.Kind,
			MediaType: nullString(row.MediaType),
			Name:      row.Name,
			Status:    row.Status,
			Rank:      int(row.Rank),
		})
	}

	return matches, nil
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

func (r *categoryDAO) Merge(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		source, err := queries.GetCategory(ctx, s.SourceID)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("merge category %s: %w", s.SourceID, daoerr.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("merge category: %w", err)
		}

		if err := queries.RepointFanficCategories(ctx, sqlcgen.RepointFanficCategoriesParams{SourceID: s.SourceID, TargetID: s.TargetID}); err != nil {
			return fmt.Errorf("repoint fanfic categories: %w", err)
		}

		if err := queries.DeleteFanficCategoriesFor(ctx, s.SourceID); err != nil {
			return fmt.Errorf("drop duplicate fanfic categories: %w", err)
		}

		clashes, err := queries.ListCharacterNameClashes(ctx, sqlcgen.ListCharacterNameClashesParams{
			TargetCategoryID: s.TargetID,
			SourceCategoryID: s.SourceID,
		})
		if err != nil {
			return fmt.Errorf("list character name clashes: %w", err)
		}

		for _, clash := range clashes {
			if err := mergeCharacter(ctx, queries, spec.CharacterMerge{SourceID: clash.SourceID, TargetID: clash.TargetID}); err != nil {
				return err
			}
		}

		if err := queries.MoveCharactersToCategory(ctx, sqlcgen.MoveCharactersToCategoryParams{
			TargetCategoryID: s.TargetID,
			SourceCategoryID: s.SourceID,
		}); err != nil {
			return fmt.Errorf("move characters: %w", err)
		}

		if err := queries.MoveCategoryAliases(ctx, sqlcgen.MoveCategoryAliasesParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
			return fmt.Errorf("move category aliases: %w", err)
		}

		if err := queries.AddCategoryAlias(ctx, sqlcgen.AddCategoryAliasParams{CategoryID: s.TargetID, Alias: source.Name}); err != nil {
			return fmt.Errorf("keep merged category name: %w", err)
		}

		if err := queries.MarkCategoryMerged(ctx, sqlcgen.MarkCategoryMergedParams{TargetID: &s.TargetID, SourceID: s.SourceID}); err != nil {
			return fmt.Errorf("mark category merged: %w", err)
		}

		return nil
	})
}

func (r *categoryDAO) ListCharacters(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error) {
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
			ID:            row.ID,
			CategoryID:    row.CategoryID,
			Name:          row.Name,
			IsOriginal:    row.IsOriginal,
			OwnerID:       row.OwnerID,
			OwnerUsername: row.OwnerUsername,
			Status:        row.Status,
		})
	}

	return characters, nil
}

func (r *categoryDAO) GetCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CharacterRow, error) {
	row, err := genQueries(r.db, tx).GetCharacter(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get character: %w", err)
	}

	return new(toCharacterRow(row)), nil
}

func (r *categoryDAO) ListCharactersByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error) {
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

func (r *categoryDAO) CharacterAliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error) {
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

func (r *categoryDAO) SearchCharacters(ctx context.Context, s spec.CharacterSearch, tx ...*sql.Tx) ([]model.CharacterMatchRow, error) {
	if len(s.CategoryIDs) == 0 {
		return nil, nil
	}

	rows, err := genQueries(r.db, tx).SearchCharacters(ctx, sqlcgen.SearchCharactersParams{
		RowLimit:    clampInt32(s.Limit),
		CategoryIds: s.CategoryIDs,
		Query:       s.Query,
	})
	if err != nil {
		return nil, fmt.Errorf("search characters: %w", err)
	}

	matches := make([]model.CharacterMatchRow, 0, len(rows))
	for _, row := range rows {
		matches = append(matches, model.CharacterMatchRow{
			ID:         row.ID,
			CategoryID: row.CategoryID,
			Name:       row.Name,
			IsOriginal: row.IsOriginal,
			Status:     row.Status,
			Rank:       int(row.Rank),
		})
	}

	return matches, nil
}

func (r *categoryDAO) CreateCharacter(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error) {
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

func (r *categoryDAO) MergeCharacter(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		return mergeCharacter(ctx, genQueries(r.db, []*sql.Tx{tx}), s)
	})
}

func mergeCharacter(ctx context.Context, queries *sqlcgen.Queries, s spec.CharacterMerge) error {
	source, err := queries.GetCharacter(ctx, s.SourceID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("merge character %s: %w", s.SourceID, daoerr.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("merge character: %w", err)
	}

	if err := queries.RepointFanficCharacters(ctx, sqlcgen.RepointFanficCharactersParams{SourceID: s.SourceID, TargetID: s.TargetID}); err != nil {
		return fmt.Errorf("repoint fanfic characters: %w", err)
	}

	if err := queries.DeleteFanficCharactersFor(ctx, s.SourceID); err != nil {
		return fmt.Errorf("drop duplicate fanfic characters: %w", err)
	}

	if err := queries.MoveCharacterAliases(ctx, sqlcgen.MoveCharacterAliasesParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("move character aliases: %w", err)
	}

	if err := queries.AddCharacterAlias(ctx, sqlcgen.AddCharacterAliasParams{CharacterID: s.TargetID, Alias: source.Name}); err != nil {
		return fmt.Errorf("keep merged character name: %w", err)
	}

	if err := queries.MarkCharacterMerged(ctx, sqlcgen.MarkCharacterMergedParams{TargetID: &s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("mark character merged: %w", err)
	}

	return nil
}
