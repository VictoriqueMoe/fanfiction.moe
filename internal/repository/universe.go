package repository

import (
	"context"
	"database/sql"
	"slices"

	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	UniverseRepository interface {
		DeleteUniverse(ctx context.Context, s spec.UniverseDelete, tx ...*sql.Tx) ([]string, error)
	}

	universeRepository struct {
		categories    CategoryRepository
		characters    CharacterRepository
		fanfics       FanficRepository
		lorePages     LorePageRepository
		comments      CommentRepository
		subscriptions SubscriptionRepository
		db            *sql.DB
	}
)

func NewUniverseRepo(
	handle *sql.DB,
	categories CategoryRepository,
	characters CharacterRepository,
	fanfics FanficRepository,
	lorePages LorePageRepository,
	comments CommentRepository,
	subscriptions SubscriptionRepository,
) UniverseRepository {
	return &universeRepository{
		categories:    categories,
		characters:    characters,
		fanfics:       fanfics,
		lorePages:     lorePages,
		comments:      comments,
		subscriptions: subscriptions,
		db:            handle,
	}
}

func (r *universeRepository) DeleteUniverse(ctx context.Context, s spec.UniverseDelete, tx ...*sql.Tx) ([]string, error) {
	var removed []string

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		stories, err := r.fanfics.ListStoriesInCategory(ctx, s.CategoryID, tx)
		if err != nil {
			return err
		}

		var owned []uuid.UUID
		for _, story := range stories {
			if story.AuthorID == s.OwnerID {
				owned = append(owned, story.FanficID)
			}
		}

		if err := r.fanfics.LockProfileOrder(ctx, s.OwnerID, tx); err != nil {
			return err
		}

		locks := spec.CountLocks{IDs: []uuid.UUID{s.CategoryID}, StoryIDs: owned, FiledIn: []uuid.UUID{s.CategoryID}}
		if err := r.fanfics.LockCounts(ctx, locks, tx); err != nil {
			return err
		}

		for _, story := range stories {
			if story.AuthorID != s.OwnerID {
				continue
			}

			paths, err := r.fanfics.DeleteFanfic(ctx, spec.FanficDelete{ID: story.FanficID, UserID: s.OwnerID, AuthorID: s.OwnerID}, tx)
			if err != nil {
				return err
			}
			removed = append(removed, paths...)
		}

		cast, err := r.characters.ListByCategories(ctx, []uuid.UUID{s.CategoryID}, tx)
		if err != nil {
			return err
		}

		for _, character := range cast {
			paths, err := r.removeCharacter(ctx, s.OwnerID, character, tx)
			if err != nil {
				return err
			}
			removed = append(removed, paths...)
		}

		pages, err := r.lorePages.ListLorePages(ctx, s.CategoryID, tx)
		if err != nil {
			return err
		}

		for _, page := range pages {
			paths, err := r.comments.CollectCommentMediaPaths(ctx, spec.CommentTarget{Kind: spec.CommentKindLorePage, ID: page.ID}, tx)
			if err != nil {
				return err
			}
			removed = append(removed, paths...)

			if err := r.lorePages.DeleteLorePage(ctx, page.ID, tx); err != nil {
				return err
			}
		}

		universe := spec.CommentTarget{Kind: spec.CommentKindUniverse, ID: s.CategoryID}
		paths, err := r.comments.CollectCommentMediaPaths(ctx, universe, tx)
		if err != nil {
			return err
		}
		removed = append(removed, paths...)

		if err := r.comments.DeleteAllComments(ctx, universe, tx); err != nil {
			return err
		}

		if err := r.subscriptions.DeleteUniverseSubscriptions(ctx, s.CategoryID, tx); err != nil {
			return err
		}

		return r.categories.MarkUniverseDeleted(ctx, s, tx)
	})
	if err != nil {
		return nil, err
	}

	return dedupePaths(removed), nil
}

func (r *universeRepository) removeCharacter(ctx context.Context, ownerID uuid.UUID, character model.CharacterSummary, tx *sql.Tx) ([]string, error) {
	stories, err := r.fanfics.ListStoriesWithCharacter(ctx, character.ID, tx)
	if err != nil {
		return nil, err
	}

	comments := spec.CommentTarget{Kind: spec.CommentKindCharacter, ID: character.ID}
	paths, err := r.comments.CollectCommentMediaPaths(ctx, comments, tx)
	if err != nil {
		return nil, err
	}

	for _, picture := range []string{character.Image.URL, character.Image.ThumbnailURL} {
		if picture != "" {
			paths = append(paths, picture)
		}
	}

	usedByOthers := slices.ContainsFunc(stories, func(story model.StoryAuthor) bool {
		return story.AuthorID != ownerID
	})

	if usedByOthers {
		if err := r.comments.DeleteAllComments(ctx, comments, tx); err != nil {
			return nil, err
		}

		return paths, r.characters.ReduceToName(ctx, character.ID, tx)
	}

	if err := r.subscriptions.DeleteCharacterSubscriptions(ctx, character.ID, tx); err != nil {
		return nil, err
	}

	return paths, r.characters.Delete(ctx, character.ID, tx)
}
