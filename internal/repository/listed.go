package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	ListedRepository interface {
		dao.ListedDAO
		SaveBatch(ctx context.Context, s spec.ExternalBatch, tx ...*sql.Tx) error
		Claim(ctx context.Context, s spec.ExternalClaim, tx ...*sql.Tx) (uuid.UUID, error)
		LinkFranchise(ctx context.Context, s spec.FranchiseLink, tx ...*sql.Tx) ([]uuid.UUID, error)
		SplitFandom(ctx context.Context, s spec.FandomSplit, tx ...*sql.Tx) ([]model.SplitOffFandom, error)
		StoreCharacterDetails(ctx context.Context, s spec.ExternalCharacterDetailsSave, tx ...*sql.Tx) error
	}

	listedRepository struct {
		dao.ListedDAO

		cache      *cache.Manager
		categories CategoryRepository
		characters CharacterRepository
		fanfics    FanficRepository
		wrangling  WranglingRepository
		pending    PendingCharacterRepository
		db         *sql.DB
	}
)

func NewListedRepo(handle *sql.DB, d dao.ListedDAO, c *cache.Manager, categories CategoryRepository, characters CharacterRepository, fanfics FanficRepository, wrangling WranglingRepository, pending PendingCharacterRepository) ListedRepository {
	return &listedRepository{ListedDAO: d, cache: c, categories: categories, characters: characters, fanfics: fanfics, wrangling: wrangling, pending: pending, db: handle}
}

func (r *listedRepository) SetTitleCategory(ctx context.Context, s spec.ExternalTitleCategory, tx ...*sql.Tx) error {
	if err := r.ListedDAO.SetTitleCategory(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.CategoryID)

	return nil
}

func (r *listedRepository) LinkTitles(ctx context.Context, s spec.ExternalLink, tx ...*sql.Tx) error {
	if err := r.ListedDAO.LinkTitles(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.Chain.CategoryID)

	return nil
}

func (r *listedRepository) RepointTitles(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := r.ListedDAO.RepointTitles(ctx, s, tx...); err != nil {
		return err
	}

	invalidateCategoryCache(ctx, r.cache, tx, s.SourceID, s.TargetID)

	return nil
}

func (r *listedRepository) StoreCharacterDetails(ctx context.Context, s spec.ExternalCharacterDetailsSave, tx ...*sql.Tx) error {
	if err := r.characters.SaveListedDetails(ctx, s, tx...); err != nil {
		return err
	}

	return r.MarkCharacterDetailsFetched(ctx, s.CharacterID, tx...)
}

func (r *listedRepository) SaveBatch(ctx context.Context, s spec.ExternalBatch, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		returned := map[model.ExternalRef]bool{}

		for _, entry := range s.Entries {
			returned[entry.ExternalRef] = true

			if entry.Parent != nil {
				if err := r.AddTitleStub(ctx, spec.ExternalTitleStub{MediaType: s.MediaType, Listing: *entry.Parent}, tx); err != nil {
					return err
				}
			}

			related := make([]model.ExternalRef, 0, len(entry.Related))
			for _, listing := range entry.Related {
				if err := r.AddTitleStub(ctx, spec.ExternalTitleStub{MediaType: s.MediaType, Listing: listing}, tx); err != nil {
					return err
				}
				related = append(related, listing.ExternalRef)
			}

			if err := r.SaveEntry(ctx, spec.ExternalSavedEntry{MediaType: s.MediaType, Entry: entry}, tx); err != nil {
				return err
			}

			if err := r.ReplaceTitleCharacters(ctx, spec.ExternalTitleCharacters{Title: entry.ExternalRef, Characters: entry.Characters}, tx); err != nil {
				return err
			}

			if err := r.ReplaceRelations(ctx, spec.ExternalRelations{Title: entry.ExternalRef, Related: related}, tx); err != nil {
				return err
			}
		}

		missing := map[model.ExternalKind][]string{}
		for _, ref := range s.Requested {
			if !returned[ref] {
				missing[ref.Kind] = append(missing[ref.Kind], ref.ExternalID)
			}
		}

		for kind, ids := range missing {
			if err := r.MarkFetched(ctx, spec.ExternalFetched{Kind: kind, ExternalIDs: ids}, tx); err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *listedRepository) Claim(ctx context.Context, s spec.ExternalClaim, tx ...*sql.Tx) (uuid.UUID, error) {
	claimed := uuid.Nil

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		title, err := r.LockTitle(ctx, s.Title, tx)
		if err != nil {
			return err
		}
		if title == nil {
			return fmt.Errorf("claim listed title %s %s: %w", s.Title.Kind, s.Title.ExternalID, daoerr.ErrNotFound)
		}

		if title.CategoryID != nil {
			claimed = *title.CategoryID

			if title.Linked {
				return nil
			}

			return r.AddWaiter(ctx, spec.ExternalWaiter{Title: s.Title, UserID: s.UserID}, tx)
		}

		claimed, err = r.fandomFor(ctx, s, tx)
		if err != nil {
			return err
		}

		if err := r.SetTitleCategory(ctx, spec.ExternalTitleCategory{Title: s.Title, CategoryID: claimed}, tx); err != nil {
			return err
		}

		if err := r.AddWaiter(ctx, spec.ExternalWaiter{Title: s.Title, UserID: s.UserID}, tx); err != nil {
			return err
		}

		if title.Fetched {
			return nil
		}

		return r.Queue(ctx, s.Title, tx)
	})
	if err != nil {
		return uuid.Nil, err
	}

	return claimed, nil
}

func (r *listedRepository) fandomFor(ctx context.Context, s spec.ExternalClaim, tx *sql.Tx) (uuid.UUID, error) {
	for _, name := range s.Names {
		existing, err := r.categories.FindListedFandom(ctx, spec.ExternalName{MediaType: s.MediaType, Name: name}, tx)
		if err != nil {
			return uuid.Nil, err
		}

		if existing != nil && existing.FromExternal {
			continue
		}

		if existing != nil {
			if _, err := r.categories.ApproveMedia(ctx, existing.ID, tx); err != nil {
				return uuid.Nil, err
			}

			return existing.ID, nil
		}

		id, err := r.categories.InsertListedFandom(ctx, spec.ExternalName{MediaType: s.MediaType, Name: name}, tx)
		if errors.Is(err, daoerr.ErrConflict) {
			continue
		}

		return id, err
	}

	return uuid.Nil, fmt.Errorf("no free fandom name for %s %s: %w", s.Title.Kind, s.Title.ExternalID, daoerr.ErrConflict)
}

func (r *listedRepository) LinkFranchise(ctx context.Context, s spec.FranchiseLink, tx ...*sql.Tx) ([]uuid.UUID, error) {
	var waiters []uuid.UUID
	target := s.Chain.CategoryID

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if len(s.MergeIDs) > 0 {
			merging := append([]uuid.UUID{target}, s.MergeIDs...)
			if err := r.fanfics.LockCounts(ctx, spec.CategoryCountLocks{IDs: merging, FiledIn: merging}, tx); err != nil {
				return err
			}
		}

		for _, source := range s.MergeIDs {
			merge := spec.CategoryMerge{SourceID: source, TargetID: target}

			if err := r.wrangling.MergeCategory(ctx, merge, tx); err != nil {
				return err
			}

			if err := r.RepointTitles(ctx, merge, tx); err != nil {
				return err
			}
		}

		for _, name := range s.Names {
			err := r.categories.Rename(ctx, spec.CategoryRename{ID: target, Name: name}, tx)
			if errors.Is(err, daoerr.ErrConflict) {
				continue
			}
			if err != nil {
				return err
			}

			break
		}

		if err := r.LinkTitles(ctx, spec.ExternalLink{Chain: s.Chain, Complete: s.Complete}, tx); err != nil {
			return err
		}

		if err := r.categories.AddListedAliases(ctx, spec.ExternalAliases{CategoryID: target, Aliases: s.Aliases}, tx); err != nil {
			return err
		}

		if _, err := r.characters.InsertListed(ctx, s.Chain, tx); err != nil {
			return err
		}

		if err := r.MapCharacters(ctx, s.Chain, tx); err != nil {
			return err
		}

		if _, err := r.characters.ReviewListed(ctx, s.Chain.Titles, tx); err != nil {
			return err
		}

		if _, err := r.characters.AddListedAliases(ctx, s.Chain.Titles, tx); err != nil {
			return err
		}

		if _, err := r.pending.AttachIn(ctx, target, tx); err != nil {
			return err
		}

		var err error
		if s.Complete {
			waiters, err = r.TakeWaiters(ctx, s.Chain.Titles, tx)
		} else {
			waiters, err = r.ListWaiters(ctx, s.Chain.Titles, tx)
		}

		return err
	})
	if err != nil {
		return nil, err
	}

	return waiters, nil
}

func (r *listedRepository) SplitFandom(ctx context.Context, s spec.FandomSplit, tx ...*sql.Tx) ([]model.SplitOffFandom, error) {
	var split []model.SplitOffFandom

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		split = nil

		touched := []uuid.UUID{s.SourceID}
		for _, part := range s.Parts {
			for _, name := range part.Names {
				existing, err := r.categories.FindListedFandom(ctx, spec.ExternalName{MediaType: s.MediaType, Name: name}, tx)
				if err != nil {
					return err
				}
				if existing != nil {
					touched = append(touched, existing.ID)
				}
			}
		}

		if err := r.fanfics.LockCounts(ctx, spec.CategoryCountLocks{IDs: touched, FiledIn: []uuid.UUID{s.SourceID}}, tx); err != nil {
			return err
		}

		for _, part := range s.Parts {
			target, err := r.fandomFor(ctx, spec.ExternalClaim{Title: part.Titles[0], MediaType: s.MediaType, Names: part.Names}, tx)
			if err != nil {
				return err
			}

			if err := r.LinkTitles(ctx, spec.ExternalLink{Chain: spec.ExternalChain{CategoryID: target, Titles: part.Titles}, Complete: true}, tx); err != nil {
				return err
			}

			if err := r.categories.MoveListedAliases(ctx, spec.FandomAliasMove{SourceID: s.SourceID, TargetID: target, Aliases: part.MovedAliases}, tx); err != nil {
				return err
			}

			if err := r.categories.AddListedAliases(ctx, spec.ExternalAliases{CategoryID: target, Aliases: part.Aliases}, tx); err != nil {
				return err
			}

			move := spec.CategoryMerge{SourceID: s.SourceID, TargetID: target}
			if _, err := r.characters.MoveListedToCategory(ctx, move, tx); err != nil {
				return err
			}

			stories, err := r.fanfics.RefileByCharacters(ctx, move, tx)
			if err != nil {
				return err
			}

			split = append(split, model.SplitOffFandom{CategoryID: target, Stories: stories})
		}

		for _, name := range s.Names {
			err := r.categories.Rename(ctx, spec.CategoryRename{ID: s.SourceID, Name: name}, tx)
			if errors.Is(err, daoerr.ErrConflict) {
				continue
			}

			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return split, nil
}
