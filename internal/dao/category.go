package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	CategoryDAO interface {
		ListSitemap(ctx context.Context, limit int, tx ...*sql.Tx) ([]model.SitemapCategory, error)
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
		Merge(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		ListUnreviewed(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCategoryRow, int, error)
		SimilarCategories(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error)
		Approve(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		Rename(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) error
		SetMediaType(ctx context.Context, s spec.CategoryMediaTypeChange, tx ...*sql.Tx) (bool, error)
		Reject(ctx context.Context, s spec.CategoryReject, tx ...*sql.Tx) ([]model.StoryAuthorRow, error)
		FindMediaByName(ctx context.Context, s spec.CategoryNameLookup, tx ...*sql.Tx) (uuid.UUID, error)
		FindCharacterByName(ctx context.Context, s spec.CharacterNameLookup, tx ...*sql.Tx) (uuid.UUID, error)

		ListCharacters(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error)
		GetCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CharacterRow, error)
		ListCharactersByIDs(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error)
		CharacterAliases(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]string, error)
		CharacterNameTaken(ctx context.Context, categoryID uuid.UUID, name string, tx ...*sql.Tx) (bool, error)
		CreateCharacter(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error)
		MergeCharacter(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		ListUnreviewedCharacters(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCharacterRow, int, error)
		SimilarCharacters(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error)
		ApproveCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		RenameCharacter(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) error
		MoveCharacter(ctx context.Context, s spec.CharacterMove, tx ...*sql.Tx) (bool, error)
		RejectCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthorRow, error)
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
		UniverseTagline:       row.UniverseTagline,
		UniverseIsOpen:        row.UniverseIsOpen,
	}
}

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

func (r *categoryDAO) ListSitemap(ctx context.Context, limit int, tx ...*sql.Tx) ([]model.SitemapCategory, error) {
	rows, err := genQueries(r.db, tx).ListSitemapCategories(ctx, int32(limit))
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

		if err := refileCategory(ctx, queries, s.SourceID, s.TargetID); err != nil {
			return err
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

func refileCategory(ctx context.Context, queries *sqlcgen.Queries, sourceID, targetID uuid.UUID) error {
	if err := queries.RepointFanficCategories(ctx, sqlcgen.RepointFanficCategoriesParams{SourceID: sourceID, TargetID: targetID}); err != nil {
		return fmt.Errorf("repoint fanfic categories: %w", err)
	}

	if err := queries.DeleteFanficCategoriesFor(ctx, sourceID); err != nil {
		return fmt.Errorf("drop duplicate fanfic categories: %w", err)
	}

	clashes, err := queries.ListCharacterNameClashes(ctx, sqlcgen.ListCharacterNameClashesParams{
		TargetCategoryID: targetID,
		SourceCategoryID: sourceID,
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
		TargetCategoryID: targetID,
		SourceCategoryID: sourceID,
	}); err != nil {
		return fmt.Errorf("move characters: %w", err)
	}

	return nil
}

func toStoryAuthors[T sqlcgen.ListStoriesInCategoryRow | sqlcgen.ListStoriesWithCharacterRow](rows []T) []model.StoryAuthorRow {
	out := make([]model.StoryAuthorRow, 0, len(rows))
	for _, row := range rows {
		story := sqlcgen.ListStoriesInCategoryRow(row)
		out = append(out, model.StoryAuthorRow{FanficID: story.ID, AuthorID: story.UserID, Title: story.Title})
	}

	return out
}

func (r *categoryDAO) ListUnreviewed(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCategoryRow, int, error) {
	queries := genQueries(r.db, tx)

	total, err := queries.CountUnreviewedMediaCategories(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count unreviewed categories: %w", err)
	}

	rows, err := queries.ListUnreviewedMediaCategories(ctx, sqlcgen.ListUnreviewedMediaCategoriesParams{RowLimit: int32(s.Limit), RowOffset: int32(s.Offset)})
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

func (r *categoryDAO) SimilarCategories(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error) {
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

func (r *categoryDAO) ListUnreviewedCharacters(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCharacterRow, int, error) {
	queries := genQueries(r.db, tx)

	total, err := queries.CountUnreviewedCharacters(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count unreviewed characters: %w", err)
	}

	rows, err := queries.ListUnreviewedCharacters(ctx, sqlcgen.ListUnreviewedCharactersParams{RowLimit: int32(s.Limit), RowOffset: int32(s.Offset)})
	if err != nil {
		return nil, 0, fmt.Errorf("list unreviewed characters: %w", err)
	}

	out := make([]model.WranglingCharacterRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.WranglingCharacterRow{
			ID:                row.ID,
			Name:              row.Name,
			CategoryID:        row.CategoryID,
			CategoryName:      row.CategoryName,
			CreatedAt:         row.CreatedAt,
			CreatedByUsername: row.CreatedByUsername,
			StoryCount:        int(row.StoryCount),
		})
	}

	return out, int(total), nil
}

func (r *categoryDAO) SimilarCharacters(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error) {
	if len(ids) == 0 {
		return map[uuid.UUID][]model.SimilarNameRow{}, nil
	}

	rows, err := genQueries(r.db, tx).ListSimilarCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list similar characters: %w", err)
	}

	similar := make(map[uuid.UUID][]model.SimilarNameRow, len(ids))
	for _, row := range rows {
		similar[row.SourceID] = append(similar[row.SourceID], model.SimilarNameRow{ID: row.ID, Name: row.Name})
	}

	return similar, nil
}

func (r *categoryDAO) Approve(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).ApproveMediaCategory(ctx, id)
	if err != nil {
		return false, fmt.Errorf("approve category: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) Rename(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		current, err := queries.GetCategory(ctx, s.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("rename category %s: %w", s.ID, daoerr.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("rename category: %w", err)
		}

		changed, err := queries.RenameMediaCategory(ctx, sqlcgen.RenameMediaCategoryParams{Name: s.Name, ID: s.ID})
		if isUniqueViolation(err) {
			return fmt.Errorf("rename category: %w", daoerr.ErrConflict)
		}
		if err != nil {
			return fmt.Errorf("rename category: %w", err)
		}
		if changed == 0 {
			return fmt.Errorf("rename category %s: %w", s.ID, daoerr.ErrNotFound)
		}

		if strings.EqualFold(current.Name, s.Name) {
			return nil
		}

		if err := queries.AddCategoryAlias(ctx, sqlcgen.AddCategoryAliasParams{CategoryID: s.ID, Alias: current.Name}); err != nil {
			return fmt.Errorf("keep the old category name: %w", err)
		}

		return nil
	})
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

func (r *categoryDAO) Reject(ctx context.Context, s spec.CategoryReject, tx ...*sql.Tx) ([]model.StoryAuthorRow, error) {
	var affected []model.StoryAuthorRow

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		stories, err := queries.ListStoriesInCategory(ctx, s.SourceID)
		if err != nil {
			return fmt.Errorf("list stories in category: %w", err)
		}

		if err := refileCategory(ctx, queries, s.SourceID, s.TargetID); err != nil {
			return err
		}

		if err := queries.MarkCategoryMerged(ctx, sqlcgen.MarkCategoryMergedParams{TargetID: &s.TargetID, SourceID: s.SourceID}); err != nil {
			return fmt.Errorf("repoint categories merged into the rejected one: %w", err)
		}

		if err := queries.DeleteCategory(ctx, s.SourceID); err != nil {
			return fmt.Errorf("delete category: %w", err)
		}

		affected = toStoryAuthors(stories)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return affected, nil
}

func (r *categoryDAO) ApproveCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).ApproveCharacter(ctx, id)
	if err != nil {
		return false, fmt.Errorf("approve character: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) RenameCharacter(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		current, err := queries.GetCharacter(ctx, s.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("rename character %s: %w", s.ID, daoerr.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("rename character: %w", err)
		}

		changed, err := queries.RenameCharacter(ctx, sqlcgen.RenameCharacterParams{Name: s.Name, ID: s.ID})
		if isUniqueViolation(err) {
			return fmt.Errorf("rename character: %w", daoerr.ErrConflict)
		}
		if err != nil {
			return fmt.Errorf("rename character: %w", err)
		}
		if changed == 0 {
			return fmt.Errorf("rename character %s: %w", s.ID, daoerr.ErrNotFound)
		}

		if strings.EqualFold(current.Name, s.Name) {
			return nil
		}

		if err := queries.AddCharacterAlias(ctx, sqlcgen.AddCharacterAliasParams{CharacterID: s.ID, Alias: current.Name}); err != nil {
			return fmt.Errorf("keep the old character name: %w", err)
		}

		return nil
	})
}

func (r *categoryDAO) MoveCharacter(ctx context.Context, s spec.CharacterMove, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).MoveCharacter(ctx, sqlcgen.MoveCharacterParams{CategoryID: s.CategoryID, ID: s.ID})
	if isUniqueViolation(err) {
		return false, fmt.Errorf("move character: %w", daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("move character: %w", err)
	}

	return changed > 0, nil
}

func (r *categoryDAO) RejectCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthorRow, error) {
	var affected []model.StoryAuthorRow

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		queries := genQueries(r.db, []*sql.Tx{tx})

		stories, err := queries.ListStoriesWithCharacter(ctx, id)
		if err != nil {
			return fmt.Errorf("list stories with character: %w", err)
		}

		if err := queries.DeleteFanficCharactersFor(ctx, id); err != nil {
			return fmt.Errorf("remove character from stories: %w", err)
		}

		if err := queries.DeleteCharacter(ctx, id); err != nil {
			return fmt.Errorf("delete character: %w", err)
		}

		affected = toStoryAuthors(stories)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return affected, nil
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

func (r *categoryDAO) CharacterNameTaken(ctx context.Context, categoryID uuid.UUID, name string, tx ...*sql.Tx) (bool, error) {
	taken, err := genQueries(r.db, tx).CharacterNameTaken(ctx, sqlcgen.CharacterNameTakenParams{CategoryID: categoryID, Name: name})
	if err != nil {
		return false, fmt.Errorf("character name taken: %w", err)
	}

	return taken, nil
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

func (r *categoryDAO) FindCharacterByName(ctx context.Context, s spec.CharacterNameLookup, tx ...*sql.Tx) (uuid.UUID, error) {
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
