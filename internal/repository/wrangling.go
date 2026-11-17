package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	WranglingRepository interface {
		MergeCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		RejectCategory(ctx context.Context, s spec.CategoryReject, tx ...*sql.Tx) ([]model.StoryAuthor, error)
		MergeCharacter(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		RejectCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthor, error)
	}

	wranglingRepository struct {
		categories    CategoryRepository
		characters    CharacterRepository
		fanfics       FanficRepository
		subscriptions SubscriptionRepository
		db            *sql.DB
	}
)

func NewWranglingRepo(handle *sql.DB, categories CategoryRepository, characters CharacterRepository, fanfics FanficRepository, subscriptions SubscriptionRepository) WranglingRepository {
	return &wranglingRepository{categories: categories, characters: characters, fanfics: fanfics, subscriptions: subscriptions, db: handle}
}

func (r *wranglingRepository) MergeCategory(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		source, err := r.categories.GetByID(ctx, s.SourceID, tx)
		if err != nil {
			return err
		}
		if source == nil {
			return fmt.Errorf("merge category %s: %w", s.SourceID, daoerr.ErrNotFound)
		}

		if err := r.refileCategory(ctx, s, tx); err != nil {
			return err
		}

		if err := r.categories.MoveAliases(ctx, s, tx); err != nil {
			return err
		}

		if err := r.categories.AddAlias(ctx, s.TargetID, source.Name, tx); err != nil {
			return err
		}

		return r.categories.MarkMerged(ctx, s, tx)
	})
}

func (r *wranglingRepository) RejectCategory(ctx context.Context, s spec.CategoryReject, tx ...*sql.Tx) ([]model.StoryAuthor, error) {
	var affected []model.StoryAuthor
	merge := spec.CategoryMerge(s)

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		stories, err := r.fanfics.ListStoriesInCategory(ctx, s.SourceID, tx)
		if err != nil {
			return err
		}

		if err := r.refileCategory(ctx, merge, tx); err != nil {
			return err
		}

		if err := r.categories.MarkMerged(ctx, merge, tx); err != nil {
			return err
		}

		if err := r.categories.Delete(ctx, s.SourceID, tx); err != nil {
			return err
		}

		affected = stories

		return nil
	})
	if err != nil {
		return nil, err
	}

	return affected, nil
}

func (r *wranglingRepository) refileCategory(ctx context.Context, s spec.CategoryMerge, tx *sql.Tx) error {
	both := []uuid.UUID{s.SourceID, s.TargetID}
	if err := r.fanfics.LockCounts(ctx, spec.CategoryCountLocks{IDs: both, FiledIn: both}, tx); err != nil {
		return err
	}

	if err := r.fanfics.RepointCategories(ctx, s, tx); err != nil {
		return err
	}

	if err := r.fanfics.DeleteCategoriesFor(ctx, s.SourceID, tx); err != nil {
		return err
	}

	if err := r.subscriptions.MoveFandomSubscriptions(ctx, s, tx); err != nil {
		return err
	}

	if err := r.subscriptions.DeleteFandomSubscriptions(ctx, s.SourceID, tx); err != nil {
		return err
	}

	clashes, err := r.characters.ListNameClashes(ctx, s, tx)
	if err != nil {
		return err
	}

	for _, clash := range clashes {
		if err := r.mergeCharacter(ctx, clash, tx); err != nil {
			return err
		}
	}

	return r.characters.MoveAllToCategory(ctx, s, tx)
}

func (r *wranglingRepository) MergeCharacter(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		return r.mergeCharacter(ctx, s, tx)
	})
}

func (r *wranglingRepository) mergeCharacter(ctx context.Context, s spec.CharacterMerge, tx *sql.Tx) error {
	source, err := r.characters.GetByID(ctx, s.SourceID, tx)
	if err != nil {
		return err
	}
	if source == nil {
		return fmt.Errorf("merge character %s: %w", s.SourceID, daoerr.ErrNotFound)
	}

	target, err := r.characters.GetByID(ctx, s.TargetID, tx)
	if err != nil {
		return err
	}
	if target == nil {
		return fmt.Errorf("merge character %s into %s: %w", s.SourceID, s.TargetID, daoerr.ErrNotFound)
	}

	if err := r.fanfics.RepointCharacters(ctx, s, tx); err != nil {
		return err
	}

	if err := r.fanfics.DeleteCharactersFor(ctx, s.SourceID, tx); err != nil {
		return err
	}

	if err := r.characters.MoveAliases(ctx, s, tx); err != nil {
		return err
	}

	if !strings.EqualFold(source.Name, target.Name) {
		if err := r.characters.AddAlias(ctx, s.TargetID, source.Name, tx); err != nil {
			return err
		}
	}

	if err := r.subscriptions.MoveCharacterSubscriptions(ctx, s, tx); err != nil {
		return err
	}

	if err := r.subscriptions.DeleteCharacterSubscriptions(ctx, s.SourceID, tx); err != nil {
		return err
	}

	if err := r.characters.AddMergedPairings(ctx, s, tx); err != nil {
		return err
	}

	if err := r.subscriptions.MovePairingSubscriptions(ctx, s, tx); err != nil {
		return err
	}

	if err := r.characters.DeletePairingsFor(ctx, s.SourceID, tx); err != nil {
		return err
	}

	return r.characters.MarkMerged(ctx, s, tx)
}

func (r *wranglingRepository) RejectCharacter(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]model.StoryAuthor, error) {
	var affected []model.StoryAuthor

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		stories, err := r.fanfics.ListStoriesWithCharacter(ctx, id, tx)
		if err != nil {
			return err
		}

		if err := r.fanfics.DeleteCharactersFor(ctx, id, tx); err != nil {
			return err
		}

		if err := r.characters.Delete(ctx, id, tx); err != nil {
			return err
		}

		affected = stories

		return nil
	})
	if err != nil {
		return nil, err
	}

	return affected, nil
}
