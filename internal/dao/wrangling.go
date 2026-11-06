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
	WranglingDAO interface {
		ListUnreviewedCategories(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCategoryRow, int, error)
		SimilarCategories(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error)
		ApproveCategory(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		RenameCategory(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) error
		SetMediaType(ctx context.Context, s spec.CategoryMediaTypeChange, tx ...*sql.Tx) (bool, error)
		MergeCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		RejectCategory(ctx context.Context, s spec.CategoryReject, tx ...*sql.Tx) ([]model.StoryAuthorRow, error)

		ListUnreviewedCharacters(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCharacterRow, int, error)
		SimilarCharacters(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error)
		ApproveCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error)
		RenameCharacter(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) error
		MoveCharacter(ctx context.Context, s spec.CharacterMove, tx ...*sql.Tx) (bool, error)
		MergeCharacter(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		RejectCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthorRow, error)
	}

	wranglingDAO struct {
		db *sql.DB
	}
)

func toStoryAuthors[T sqlcgen.ListStoriesInCategoryRow | sqlcgen.ListStoriesWithCharacterRow](rows []T) []model.StoryAuthorRow {
	out := make([]model.StoryAuthorRow, 0, len(rows))
	for _, row := range rows {
		story := sqlcgen.ListStoriesInCategoryRow(row)
		out = append(out, model.StoryAuthorRow{FanficID: story.ID, AuthorID: story.UserID, Title: story.Title})
	}

	return out
}

func (r *wranglingDAO) ListUnreviewedCategories(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCategoryRow, int, error) {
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

func (r *wranglingDAO) SimilarCategories(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error) {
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

func (r *wranglingDAO) ApproveCategory(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).ApproveMediaCategory(ctx, id)
	if err != nil {
		return false, fmt.Errorf("approve category: %w", err)
	}

	return changed > 0, nil
}

func (r *wranglingDAO) RenameCategory(ctx context.Context, s spec.CategoryRename, tx ...*sql.Tx) error {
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

func (r *wranglingDAO) SetMediaType(ctx context.Context, s spec.CategoryMediaTypeChange, tx ...*sql.Tx) (bool, error) {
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

func (r *wranglingDAO) MergeCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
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

func (r *wranglingDAO) RejectCategory(ctx context.Context, s spec.CategoryReject, tx ...*sql.Tx) ([]model.StoryAuthorRow, error) {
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

func (r *wranglingDAO) ListUnreviewedCharacters(ctx context.Context, s spec.WranglingPage, tx ...*sql.Tx) ([]model.WranglingCharacterRow, int, error) {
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

func (r *wranglingDAO) SimilarCharacters(ctx context.Context, ids []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.SimilarNameRow, error) {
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

func (r *wranglingDAO) ApproveCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).ApproveCharacter(ctx, id)
	if err != nil {
		return false, fmt.Errorf("approve character: %w", err)
	}

	return changed > 0, nil
}

func (r *wranglingDAO) RenameCharacter(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) error {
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

func (r *wranglingDAO) MoveCharacter(ctx context.Context, s spec.CharacterMove, tx ...*sql.Tx) (bool, error) {
	changed, err := genQueries(r.db, tx).MoveCharacter(ctx, sqlcgen.MoveCharacterParams{CategoryID: s.CategoryID, ID: s.ID})
	if isUniqueViolation(err) {
		return false, fmt.Errorf("move character: %w", daoerr.ErrConflict)
	}
	if err != nil {
		return false, fmt.Errorf("move character: %w", err)
	}

	return changed > 0, nil
}

func (r *wranglingDAO) MergeCharacter(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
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

func (r *wranglingDAO) RejectCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthorRow, error) {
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
