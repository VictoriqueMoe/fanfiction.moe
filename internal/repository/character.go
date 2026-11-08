package repository

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	CharacterRepository interface {
		dao.CharacterDAO
		ReplaceRelationships(ctx context.Context, s spec.CharacterRelationships, tx ...*sql.Tx) error
		Rename(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) error
	}

	characterRepository struct {
		dao.CharacterDAO
		cache *cache.Manager
		db    *sql.DB
	}
)

func NewCharacterRepo(handle *sql.DB, d dao.CharacterDAO, cache *cache.Manager) CharacterRepository {
	return &characterRepository{CharacterDAO: d, cache: cache, db: handle}
}

func (r *characterRepository) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.CharacterRow, error) {
	if len(tx) > 0 {
		return r.CharacterDAO.GetByID(ctx, id, tx...)
	}

	return r.cache.Load(ctx, cache.Character.Key(id.String()), func(ctx context.Context) (*model.CharacterRow, error) {
		return r.CharacterDAO.GetByID(ctx, id)
	})
}

func (r *characterRepository) ListByCategories(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterRow, error) {
	if len(tx) > 0 || len(categoryIDs) != 1 {
		return r.CharacterDAO.ListByCategories(ctx, categoryIDs, tx...)
	}

	return r.cache.Load(ctx, cache.CharacterCast.Key(categoryIDs[0].String()), func(ctx context.Context) ([]model.CharacterRow, error) {
		return r.CharacterDAO.ListByCategories(ctx, categoryIDs)
	})
}

func (r *characterRepository) Create(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := r.CharacterDAO.Create(ctx, s, tx...)
	if err != nil {
		return uuid.Nil, err
	}

	invalidateCharacterCache(ctx, r.cache, nil, s.CategoryID)

	return id, nil
}

func (r *characterRepository) InsertListed(ctx context.Context, s spec.ExternalChain, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := r.CharacterDAO.InsertListed(ctx, s, tx...)
	if err != nil {
		return nil, err
	}

	written, err := r.CharacterDAO.ListByIDs(ctx, ids, tx...)
	if err != nil {
		return nil, err
	}

	invalidateCharacterCache(ctx, r.cache, written, s.CategoryID)

	return ids, nil
}

func (r *characterRepository) ReviewListed(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := r.CharacterDAO.ReviewListed(ctx, titles, tx...)
	if err != nil {
		return nil, err
	}

	reviewed, err := r.CharacterDAO.ListByIDs(ctx, ids, tx...)
	if err != nil {
		return nil, err
	}

	invalidateCharacterCache(ctx, r.cache, reviewed)

	return ids, nil
}

func (r *characterRepository) SaveListedDetails(ctx context.Context, s spec.ExternalCharacterDetailsSave, tx ...*sql.Tx) error {
	detailing, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{s.CharacterID}, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.SaveListedDetails(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, detailing)

	return nil
}

func (r *characterRepository) UpdateProfile(ctx context.Context, s spec.CharacterProfile, tx ...*sql.Tx) error {
	editing, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{s.ID}, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.UpdateProfile(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, editing)

	return nil
}

func (r *characterRepository) SetImage(ctx context.Context, s spec.CharacterImage, tx ...*sql.Tx) error {
	editing, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{s.ID}, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.SetImage(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, editing)

	return nil
}

func (r *characterRepository) ReplaceRelationships(ctx context.Context, s spec.CharacterRelationships, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.DeleteRelationships(ctx, s.CharacterID, tx); err != nil {
			return err
		}

		for _, relationship := range s.Relationships {
			if err := r.AddRelationship(ctx, s.CharacterID, relationship, tx); err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *characterRepository) Approve(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	approving, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return false, err
	}

	approved, err := r.CharacterDAO.Approve(ctx, id, tx...)
	if err != nil {
		return false, err
	}

	invalidateCharacterCache(ctx, r.cache, approving)

	return approved, nil
}

func (r *characterRepository) Rename(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) error {
	var renaming *model.CharacterRow

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		current, err := r.CharacterDAO.GetByID(ctx, s.ID, tx)
		if err != nil {
			return err
		}
		if current == nil {
			return fmt.Errorf("rename character %s: %w", s.ID, daoerr.ErrNotFound)
		}
		renaming = current

		renamed, err := r.UpdateName(ctx, s, tx)
		if err != nil {
			return err
		}
		if !renamed {
			return fmt.Errorf("rename character %s: %w", s.ID, daoerr.ErrNotFound)
		}

		if strings.EqualFold(current.Name, s.Name) {
			return nil
		}

		return r.AddAlias(ctx, s.ID, current.Name, tx)
	})
	if err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, []model.CharacterRow{*renaming})

	return nil
}

func (r *characterRepository) Move(ctx context.Context, s spec.CharacterMove, tx ...*sql.Tx) (bool, error) {
	moving, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{s.ID}, tx...)
	if err != nil {
		return false, err
	}

	moved, err := r.CharacterDAO.Move(ctx, s, tx...)
	if err != nil {
		return false, err
	}

	invalidateCharacterCache(ctx, r.cache, moving, s.CategoryID)

	return moved, nil
}

func (r *characterRepository) MoveAllToCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	moving, err := r.CharacterDAO.ListByCategories(ctx, []uuid.UUID{s.SourceID}, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.MoveAllToCategory(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, moving, s.SourceID, s.TargetID)

	return nil
}

func (r *characterRepository) MarkMerged(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	merging, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{s.SourceID, s.TargetID}, tx...)
	if err != nil {
		return err
	}

	mergedBefore, err := r.CharacterDAO.ListMergedInto(ctx, s.SourceID, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.MarkMerged(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, slices.Concat(merging, mergedBefore))

	return nil
}

func (r *characterRepository) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	deleting, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.Delete(ctx, id, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, deleting)

	return nil
}

func invalidateCharacterCache(ctx context.Context, c *cache.Manager, characters []model.CharacterRow, categoryIDs ...uuid.UUID) {
	var keys []cache.Key
	for _, character := range characters {
		keys = append(keys, cache.Character.Key(character.ID.String()), cache.CharacterCast.Key(character.CategoryID.String()))
	}

	for _, categoryID := range categoryIDs {
		keys = append(keys, cache.CharacterCast.Key(categoryID.String()))
	}

	if err := c.Del(ctx, keys...); err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("failed to invalidate character cache after write")
	}
}
