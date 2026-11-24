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
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	CharacterRepository interface {
		dao.CharacterDAO
		ReplaceRelationships(ctx context.Context, s spec.CharacterRelationships, tx ...*sql.Tx) error
		Rename(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) error
		RemoveUnused(ctx context.Context, character model.CharacterSummary, tx ...*sql.Tx) ([]string, error)
	}

	characterRepository struct {
		dao.CharacterDAO
		comments      CommentRepository
		subscriptions SubscriptionRepository
		cache         *cache.Manager
		db            *sql.DB
	}
)

func NewCharacterRepo(handle *sql.DB, d dao.CharacterDAO, cache *cache.Manager, comments CommentRepository, subscriptions SubscriptionRepository) CharacterRepository {
	return &characterRepository{CharacterDAO: d, comments: comments, subscriptions: subscriptions, cache: cache, db: handle}
}

func (r *characterRepository) GetByID(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Character, error) {
	if len(tx) > 0 {
		return r.CharacterDAO.GetByID(ctx, id, tx...)
	}

	return r.cache.Load(ctx, cache.Character.Key(id.String()), func(ctx context.Context) (*model.Character, error) {
		return r.CharacterDAO.GetByID(ctx, id)
	})
}

func (r *characterRepository) ListByCategories(ctx context.Context, categoryIDs []uuid.UUID, tx ...*sql.Tx) ([]model.CharacterSummary, error) {
	if len(tx) > 0 || len(categoryIDs) != 1 {
		return r.CharacterDAO.ListByCategories(ctx, categoryIDs, tx...)
	}

	return r.cache.Load(ctx, cache.CharacterCast.Key(categoryIDs[0].String()), func(ctx context.Context) ([]model.CharacterSummary, error) {
		return r.CharacterDAO.ListByCategories(ctx, categoryIDs)
	})
}

func (r *characterRepository) Create(ctx context.Context, s spec.NewCharacter, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := r.CharacterDAO.Create(ctx, s, tx...)
	if err != nil {
		return uuid.Nil, err
	}

	if s.CategoryID != nil {
		invalidateCharacterCache(ctx, r.cache, tx, nil, *s.CategoryID)
	}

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

	invalidateCharacterCache(ctx, r.cache, tx, written, s.CategoryID)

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

	invalidateCharacterCache(ctx, r.cache, tx, reviewed)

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

	invalidateCharacterCache(ctx, r.cache, tx, detailing)

	return nil
}

func (r *characterRepository) AddListedAliases(ctx context.Context, titles []model.ExternalRef, tx ...*sql.Tx) ([]uuid.UUID, error) {
	changed, err := r.CharacterDAO.AddListedAliases(ctx, titles, tx...)
	if err != nil {
		return nil, err
	}

	invalidateCharacterCacheByID(ctx, r.cache, tx, changed...)

	return changed, nil
}

func (r *characterRepository) AddAlias(ctx context.Context, characterID uuid.UUID, alias string, tx ...*sql.Tx) error {
	if err := r.CharacterDAO.AddAlias(ctx, characterID, alias, tx...); err != nil {
		return err
	}

	invalidateCharacterCacheByID(ctx, r.cache, tx, characterID)

	return nil
}

func (r *characterRepository) MoveAliases(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	if err := r.CharacterDAO.MoveAliases(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCharacterCacheByID(ctx, r.cache, tx, s.TargetID)

	return nil
}

func (r *characterRepository) DeleteRelationships(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	related, err := r.CharacterDAO.DeleteRelationships(ctx, id, tx...)
	if err != nil {
		return nil, err
	}

	invalidateCharacterCacheByID(ctx, r.cache, tx, append(related, id)...)

	return related, nil
}

func (r *characterRepository) AddRelationship(ctx context.Context, characterID uuid.UUID, s spec.CharacterRelationship, tx ...*sql.Tx) error {
	if err := r.CharacterDAO.AddRelationship(ctx, characterID, s, tx...); err != nil {
		return err
	}

	invalidateCharacterCacheByID(ctx, r.cache, tx, characterID, s.RelatedID)

	return nil
}

func (r *characterRepository) UpdateProfile(ctx context.Context, s spec.CharacterProfile, tx ...*sql.Tx) error {
	editing, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{s.ID}, tx...)
	if err != nil {
		return err
	}

	related, err := r.CharacterDAO.ListRelatedTo(ctx, []uuid.UUID{s.ID}, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.UpdateProfile(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, tx, editing)
	invalidateCharacterCacheByID(ctx, r.cache, tx, related...)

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

	invalidateCharacterCache(ctx, r.cache, tx, editing)

	return nil
}

func (r *characterRepository) ReplaceRelationships(ctx context.Context, s spec.CharacterRelationships, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if _, err := r.DeleteRelationships(ctx, s.CharacterID, tx); err != nil {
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

	invalidateCharacterCache(ctx, r.cache, tx, approving)

	return approved, nil
}

func (r *characterRepository) Rename(ctx context.Context, s spec.CharacterRename, tx ...*sql.Tx) error {
	var renaming model.CharacterSummary
	var related []uuid.UUID

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		current, err := r.CharacterDAO.GetByID(ctx, s.ID, tx)
		if err != nil {
			return err
		}
		if current == nil {
			return fmt.Errorf("rename character %s: %w", s.ID, daoerr.ErrNotFound)
		}
		renaming = current.CharacterSummary

		related, err = r.CharacterDAO.ListRelatedTo(ctx, []uuid.UUID{s.ID}, tx)
		if err != nil {
			return err
		}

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

	invalidateCharacterCache(ctx, r.cache, tx, []model.CharacterSummary{renaming})
	invalidateCharacterCacheByID(ctx, r.cache, tx, related...)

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

	invalidateCharacterCache(ctx, r.cache, tx, moving, s.CategoryID)

	return moved, nil
}

func (r *characterRepository) MakeCanon(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	converting, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return false, err
	}

	made, err := r.CharacterDAO.MakeCanon(ctx, id, tx...)
	if err != nil {
		return false, err
	}

	invalidateCharacterCache(ctx, r.cache, tx, converting)

	return made, nil
}

func (r *characterRepository) MarkFanMade(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (bool, error) {
	marking, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return false, err
	}

	marked, err := r.CharacterDAO.MarkFanMade(ctx, id, tx...)
	if err != nil {
		return false, err
	}

	invalidateCharacterCache(ctx, r.cache, tx, marking)

	return marked, nil
}

func (r *characterRepository) MakeOriginal(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*uuid.UUID, error) {
	converting, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return nil, err
	}

	owner, err := r.CharacterDAO.MakeOriginal(ctx, id, tx...)
	if err != nil {
		return nil, err
	}

	invalidateCharacterCache(ctx, r.cache, tx, converting)

	return owner, nil
}

func (r *characterRepository) MoveListedToCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) ([]uuid.UUID, error) {
	moved, err := r.CharacterDAO.MoveListedToCategory(ctx, s, tx...)
	if err != nil {
		return nil, err
	}

	invalidateCharacterCacheByID(ctx, r.cache, tx, moved...)
	invalidateCharacterCache(ctx, r.cache, tx, nil, s.SourceID, s.TargetID)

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

	invalidateCharacterCache(ctx, r.cache, tx, moving, s.SourceID, s.TargetID)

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

	invalidateCharacterCache(ctx, r.cache, tx, slices.Concat(merging, mergedBefore))

	return nil
}

func (r *characterRepository) ReduceToName(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	reducing, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return err
	}

	related, err := r.CharacterDAO.ListRelatedTo(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.ReduceToName(ctx, id, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, tx, reducing)
	invalidateCharacterCacheByID(ctx, r.cache, tx, related...)

	return nil
}

func (r *characterRepository) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	deleting, err := r.CharacterDAO.ListByIDs(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return err
	}

	related, err := r.CharacterDAO.ListRelatedTo(ctx, []uuid.UUID{id}, tx...)
	if err != nil {
		return err
	}

	if err := r.CharacterDAO.Delete(ctx, id, tx...); err != nil {
		return err
	}

	invalidateCharacterCache(ctx, r.cache, tx, deleting)
	invalidateCharacterCacheByID(ctx, r.cache, tx, related...)

	return nil
}

func (r *characterRepository) RemoveUnused(ctx context.Context, character model.CharacterSummary, tx ...*sql.Tx) ([]string, error) {
	var (
		paths   []string
		related []uuid.UUID
	)

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		var err error
		paths, err = r.comments.CollectCommentMediaPaths(ctx, spec.CommentTarget{Kind: spec.CommentKindCharacter, ID: character.ID}, tx)
		if err != nil {
			return err
		}

		related, err = r.CharacterDAO.ListRelatedTo(ctx, []uuid.UUID{character.ID}, tx)
		if err != nil {
			return err
		}

		if err := r.subscriptions.DeleteCharacterSubscriptions(ctx, character.ID, tx); err != nil {
			return err
		}

		if err := r.subscriptions.DeleteCharacterPairingSubscriptions(ctx, character.ID, tx); err != nil {
			return err
		}

		deleted, err := r.CharacterDAO.DeleteUnused(ctx, character.ID, tx)
		if err != nil {
			return err
		}
		if !deleted {
			return fmt.Errorf("delete character %s: %w", character.ID, daoerr.ErrConflict)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, picture := range []string{character.Image.URL, character.Image.ThumbnailURL} {
		if picture != "" {
			paths = append(paths, picture)
		}
	}

	invalidateCharacterCache(ctx, r.cache, tx, []model.CharacterSummary{character})
	invalidateCharacterCacheByID(ctx, r.cache, tx, related...)

	return dedupePaths(paths), nil
}

func invalidateCharacterCacheByID(ctx context.Context, c *cache.Manager, tx []*sql.Tx, ids ...uuid.UUID) {
	keys := make([]cache.Key, 0, len(ids))
	for _, id := range ids {
		keys = append(keys, cache.Character.Key(id.String()))
	}

	invalidateAfterCommit(ctx, c, tx, keys)
}

func invalidateCharacterCache(ctx context.Context, c *cache.Manager, tx []*sql.Tx, characters []model.CharacterSummary, categoryIDs ...uuid.UUID) {
	var keys []cache.Key
	for _, character := range characters {
		keys = append(keys, cache.Character.Key(character.ID.String()))
		if character.CategoryID != nil {
			keys = append(keys, cache.CharacterCast.Key(character.CategoryID.String()))
		}
	}

	for _, categoryID := range categoryIDs {
		keys = append(keys, cache.CharacterCast.Key(categoryID.String()))
	}

	invalidateAfterCommit(ctx, c, tx, keys)
}
