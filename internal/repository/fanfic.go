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
	FanficRepository interface {
		dao.FanficDAO

		CreateWithDetails(ctx context.Context, s spec.NewFanfic, tx ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error)
		UpdateWithDetails(ctx context.Context, s spec.FanficUpdate, tx ...*sql.Tx) (firstPublished bool, saved spec.FanficRelations, err error)
		DeleteFanfic(ctx context.Context, s spec.FanficDelete, tx ...*sql.Tx) ([]string, error)
		ReorderProfile(ctx context.Context, s spec.FanficProfileMove, tx ...*sql.Tx) error
		LockCounts(ctx context.Context, s spec.CountLocks, tx ...*sql.Tx) error
		CreateChapterWithCount(ctx context.Context, s spec.NewChapter, tx ...*sql.Tx) (uuid.UUID, error)
		UpdateChapterWithCount(ctx context.Context, s spec.ChapterUpdate, tx ...*sql.Tx) ([]string, error)
		DeleteChapterWithCount(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]string, error)
		RecordView(ctx context.Context, s spec.ViewRecord, tx ...*sql.Tx) (bool, error)
		SaveViewCounts(ctx context.Context, counts spec.ViewCounts, tx ...*sql.Tx) error
	}

	fanficRepository struct {
		db *sql.DB
		dao.FanficDAO
		comments   CommentRepository
		categories CategoryRepository
		characters CharacterRepository
		cache      *cache.Manager
	}
)

func NewFanficRepo(database *sql.DB, fanficDAO dao.FanficDAO, comments CommentRepository, categories CategoryRepository, characters CharacterRepository, c *cache.Manager) FanficRepository {
	return &fanficRepository{db: database, FanficDAO: fanficDAO, comments: comments, categories: categories, characters: characters, cache: c}
}

func hasTag(tags []string, tag string) bool {
	return slices.ContainsFunc(tags, func(other string) bool { return strings.EqualFold(other, tag) })
}

func countLocks(current *model.FanficCountState, fields spec.FanficFields, relations spec.FanficRelations) ([]string, spec.CountLocks) {
	var before model.FanficCountState
	if current != nil {
		before = *current
	}

	tagCountsMove := current == nil || before.Status != fields.Status || before.Rating != fields.Rating ||
		before.Visibility != fields.Visibility
	storyCountsMove := tagCountsMove || before.Visibility != fields.Visibility

	var tags []string
	if tagCountsMove {
		tags = slices.Concat(before.Tags, relations.Tags)
	} else {
		for _, tag := range before.Tags {
			if !hasTag(relations.Tags, tag) {
				tags = append(tags, tag)
			}
		}
		for _, tag := range relations.Tags {
			if !hasTag(before.Tags, tag) {
				tags = append(tags, tag)
			}
		}
	}

	fandomsMove := len(relations.NewFandoms) > 0 || len(before.CategoryIDs) != len(relations.CategoryIDs) ||
		slices.ContainsFunc(relations.CategoryIDs, func(id uuid.UUID) bool { return !slices.Contains(before.CategoryIDs, id) })
	if !storyCountsMove && !fandomsMove {
		return tags, spec.CountLocks{}
	}

	locks := spec.CountLocks{IDs: slices.Concat(before.CategoryIDs, relations.CategoryIDs)}
	for _, fandom := range relations.NewFandoms {
		locks.Scopes = append(locks.Scopes, fandom.MediaType)
	}
	if (current != nil && len(before.CategoryIDs) == 0) || len(relations.CategoryIDs)+len(relations.NewFandoms) == 0 {
		locks.Scopes = append(locks.Scopes, model.NoFandomScope)
	}

	return tags, locks
}

func (r *fanficRepository) LockCounts(ctx context.Context, s spec.CountLocks, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if len(s.StoryIDs) > 0 {
			if err := r.FanficDAO.LockTagsOf(ctx, s.StoryIDs, tx); err != nil {
				return err
			}
		}

		if err := r.categories.LockForCounting(ctx, s, tx); err != nil {
			return err
		}

		if len(s.StoryIDs) == 0 && s.ReactedBy == uuid.Nil {
			return nil
		}

		return r.FanficDAO.LockStoryRows(ctx, s, tx)
	})
}

func (r *fanficRepository) lockCounts(ctx context.Context, current *model.FanficCountState, fields spec.FanficFields, relations spec.FanficRelations, tx *sql.Tx) error {
	tags, locks := countLocks(current, fields, relations)

	if len(tags) > 0 {
		if err := r.FanficDAO.LockTags(ctx, tags, tx); err != nil {
			return err
		}
	}

	if len(locks.IDs) == 0 && len(locks.Scopes) == 0 {
		return nil
	}

	return r.categories.LockForCounting(ctx, locks, tx)
}

func (r *fanficRepository) createNew(ctx context.Context, relations spec.FanficRelations, tx *sql.Tx) (spec.FanficRelations, error) {
	fandoms := make([]uuid.UUID, 0, len(relations.NewFandoms))
	for _, fandom := range relations.NewFandoms {
		id, err := r.categories.CreateMedia(ctx, fandom, tx)
		if err != nil {
			return spec.FanficRelations{}, err
		}

		fandoms = append(fandoms, id)
	}

	saved := relations
	saved.CategoryIDs = slices.Concat(relations.CategoryIDs, fandoms)
	saved.NewFandoms = nil
	saved.Characters = make([]spec.FanficCharacterChoice, 0, len(relations.Characters))

	for _, choice := range relations.Characters {
		if choice.New == nil {
			saved.Characters = append(saved.Characters, choice)
			continue
		}

		character := *choice.New
		if choice.NewFandom != nil {
			character.CategoryID = &fandoms[*choice.NewFandom]
		}

		id, err := r.characters.Create(ctx, character, tx)
		if err != nil {
			return spec.FanficRelations{}, err
		}

		saved.Characters = append(saved.Characters, spec.FanficCharacterChoice{CharacterID: id})
	}

	return saved, nil
}

func (r *fanficRepository) CreateWithDetails(ctx context.Context, s spec.NewFanfic, tx ...*sql.Tx) (uuid.UUID, spec.FanficRelations, error) {
	var created uuid.UUID
	var saved spec.FanficRelations

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.FanficDAO.LockProfileOrder(ctx, s.UserID, tx); err != nil {
			return err
		}

		if err := r.lockCounts(ctx, nil, s.FanficFields, s.Relations, tx); err != nil {
			return err
		}

		var err error
		created, err = r.FanficDAO.Create(ctx, s, tx)
		if err != nil {
			return err
		}

		saved, err = r.createNew(ctx, s.Relations, tx)
		if err != nil {
			return err
		}

		if err := r.FanficDAO.ReplaceRelations(ctx, created, saved, tx); err != nil {
			return err
		}

		if s.FirstChapter == nil {
			return nil
		}

		chapter := *s.FirstChapter
		chapter.FanficID = created
		chapter.ChapterNum = 1
		row, err := r.FanficDAO.CreateChapter(ctx, chapter, tx)
		if err != nil {
			return err
		}

		if _, err := r.FanficDAO.SetChapterImages(ctx, spec.ChapterImages{ChapterID: row.ID, AuthorID: chapter.AuthorID, EditorID: chapter.AuthorID, URLs: chapter.Images}, tx); err != nil {
			return err
		}

		return r.FanficDAO.UpdateWordCount(ctx, created, tx)
	})
	if err != nil {
		return uuid.Nil, spec.FanficRelations{}, err
	}

	return created, saved, nil
}

func (r *fanficRepository) UpdateWithDetails(ctx context.Context, s spec.FanficUpdate, tx ...*sql.Tx) (bool, spec.FanficRelations, error) {
	var firstPublished bool
	var saved spec.FanficRelations

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		current, err := r.FanficDAO.GetCountState(ctx, s.ID, tx)
		if err != nil {
			return err
		}

		if current != nil {
			if err := r.FanficDAO.LockProfileOrder(ctx, current.AuthorID, tx); err != nil {
				return err
			}

			current, err = r.FanficDAO.GetCountState(ctx, s.ID, tx)
			if err != nil {
				return err
			}
		}

		if current != nil {
			if err := r.lockCounts(ctx, current, s.FanficFields, s.Relations, tx); err != nil {
				return err
			}

			if mayPost(current, s.FanficFields) {
				if err := r.FanficDAO.LockStoriesOfAuthor(ctx, current.AuthorID, tx); err != nil {
					return err
				}
			}
		}

		updated, err := r.FanficDAO.Update(ctx, s, tx)
		if err != nil {
			return err
		}

		firstPublished = updated.FirstPublished

		if updated.Returned && current != nil {
			if err := r.placeOnProfile(ctx, spec.FanficProfileMove{ID: s.ID, AuthorID: current.AuthorID, Place: 1}, tx); err != nil {
				return err
			}
		}

		saved, err = r.createNew(ctx, s.Relations, tx)
		if err != nil {
			return err
		}

		return r.FanficDAO.ReplaceRelations(ctx, s.ID, saved, tx)
	})
	if err != nil {
		return false, spec.FanficRelations{}, err
	}

	return firstPublished, saved, nil
}

func (r *fanficRepository) DeleteFanfic(ctx context.Context, s spec.FanficDelete, tx ...*sql.Tx) ([]string, error) {
	var paths []string

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.LockCounts(ctx, spec.CountLocks{StoryIDs: []uuid.UUID{s.ID}}, tx); err != nil {
			return err
		}

		coverPaths, err := r.FanficDAO.GetCoverImagePaths(ctx, s.ID, tx)
		if err != nil {
			return err
		}

		commentPaths, err := r.comments.CollectCommentMediaPaths(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: s.ID}, tx)
		if err != nil {
			return err
		}

		picturePaths, err := r.FanficDAO.ListImagesOnlyInFanfic(ctx, s.ID, tx)
		if err != nil {
			return err
		}

		collected := slices.Concat(coverPaths, commentPaths, picturePaths)

		if s.AsAdmin {
			err = r.FanficDAO.DeleteAsAdmin(ctx, s.ID, tx)
		} else {
			err = r.FanficDAO.Delete(ctx, spec.OwnedDeletion{ID: s.ID, UserID: s.UserID}, tx)
		}
		if err != nil {
			return err
		}

		paths = dedupePaths(collected)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return paths, nil
}

func (r *fanficRepository) ReorderProfile(ctx context.Context, s spec.FanficProfileMove, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.FanficDAO.LockProfileOrder(ctx, s.AuthorID, tx); err != nil {
			return err
		}

		return r.placeOnProfile(ctx, s, tx)
	})
}

func (r *fanficRepository) placeOnProfile(ctx context.Context, s spec.FanficProfileMove, tx *sql.Tx) error {
	if err := r.FanficDAO.LockStoriesOfAuthor(ctx, s.AuthorID, tx); err != nil {
		return err
	}

	position, err := r.FanficDAO.ProfilePositionAt(ctx, s.AuthorID, s.Place-1, tx)
	if err != nil {
		return err
	}

	if position == nil {
		position, err = r.FanficDAO.LowestProfilePosition(ctx, s.AuthorID, tx)
		if err != nil {
			return err
		}
	}

	if position == nil {
		return fmt.Errorf("place story on profile: %w", daoerr.ErrNotFound)
	}

	return r.FanficDAO.MoveOnProfile(ctx, s.ID, *position, tx)
}

func mayPost(current *model.FanficCountState, fields spec.FanficFields) bool {
	return fields.Status != model.FanficStatusDraft &&
		(current.Status == model.FanficStatusDraft ||
			(current.Visibility == model.FanficVisibilityUnlisted && fields.Visibility != model.FanficVisibilityUnlisted))
}

func (r *fanficRepository) CreateChapterWithCount(ctx context.Context, s spec.NewChapter, tx ...*sql.Tx) (uuid.UUID, error) {
	var created uuid.UUID

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		next, err := r.FanficDAO.GetNextChapterNumber(ctx, s.FanficID, tx)
		if err != nil {
			return err
		}

		s.ChapterNum = next
		row, err := r.FanficDAO.CreateChapter(ctx, s, tx)
		if err != nil {
			return err
		}

		created = row.ID

		if _, err := r.FanficDAO.SetChapterImages(ctx, spec.ChapterImages{ChapterID: row.ID, AuthorID: s.AuthorID, EditorID: s.AuthorID, URLs: s.Images}, tx); err != nil {
			return err
		}

		if err := r.FanficDAO.UpdateWordCount(ctx, s.FanficID, tx); err != nil {
			return err
		}

		return r.FanficDAO.Touch(ctx, s.FanficID, tx)
	})
	if err != nil {
		return uuid.Nil, err
	}

	return created, nil
}

func (r *fanficRepository) UpdateChapterWithCount(ctx context.Context, s spec.ChapterUpdate, tx ...*sql.Tx) ([]string, error) {
	var removed []string

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.FanficDAO.UpdateChapter(ctx, s, tx); err != nil {
			return err
		}

		var err error
		removed, err = r.FanficDAO.SetChapterImages(ctx, spec.ChapterImages{ChapterID: s.ID, AuthorID: s.AuthorID, EditorID: s.EditorID, URLs: s.Images}, tx)
		if err != nil {
			return err
		}

		if err := r.FanficDAO.UpdateWordCount(ctx, s.FanficID, tx); err != nil {
			return err
		}

		if !s.ShowAsUpdate {
			return nil
		}

		return r.FanficDAO.Touch(ctx, s.FanficID, tx)
	})
	if err != nil {
		return nil, err
	}

	return removed, nil
}

func (r *fanficRepository) DeleteChapterWithCount(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) ([]string, error) {
	var pictures []string

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		ref, err := r.FanficDAO.GetChapterRef(ctx, id, tx)
		if err != nil {
			return err
		}

		if err := r.FanficDAO.LockStoryRows(ctx, spec.CountLocks{StoryIDs: []uuid.UUID{ref.FanficID}}, tx); err != nil {
			return err
		}

		pictures, err = r.FanficDAO.ListImagesOnlyInChapter(ctx, id, tx)
		if err != nil {
			return err
		}

		if err := r.FanficDAO.DeleteChapter(ctx, id, tx); err != nil {
			return err
		}

		return r.FanficDAO.UpdateWordCount(ctx, ref.FanficID, tx)
	})
	if err != nil {
		return nil, err
	}

	return pictures, nil
}

func (r *fanficRepository) RecordView(ctx context.Context, s spec.ViewRecord, tx ...*sql.Tx) (bool, error) {
	var inserted bool

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		ok, err := r.FanficDAO.RecordView(ctx, s, tx)
		if err != nil || !ok {
			return err
		}

		inserted = true

		if err := r.cache.Push(ctx, cache.ViewQueue.Key(), s.TargetID.String()); err == nil {
			return nil
		}

		return r.FanficDAO.IncrementViewCount(ctx, s.TargetID, tx)
	})
	if err != nil {
		return false, err
	}

	return inserted, nil
}

func (r *fanficRepository) SaveViewCounts(ctx context.Context, counts spec.ViewCounts, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		return r.FanficDAO.AddViewCounts(ctx, counts, tx)
	})
}
