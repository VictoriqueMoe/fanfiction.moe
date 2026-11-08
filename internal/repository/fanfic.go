package repository

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	FanficRepository interface {
		dao.FanficDAO

		CreateWithDetails(ctx context.Context, s spec.NewFanfic, tx ...*sql.Tx) (uuid.UUID, error)
		UpdateWithDetails(ctx context.Context, s spec.FanficUpdate, tx ...*sql.Tx) (firstPublished bool, err error)
		DeleteFanfic(ctx context.Context, s spec.FanficDelete, tx ...*sql.Tx) ([]string, error)
		CreateChapterWithCount(ctx context.Context, s spec.NewChapter, tx ...*sql.Tx) (uuid.UUID, error)
		UpdateChapterWithCount(ctx context.Context, s spec.ChapterUpdate, tx ...*sql.Tx) error
		DeleteChapterWithCount(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		RecordView(ctx context.Context, s spec.ViewRecord, tx ...*sql.Tx) (bool, error)
		LoadWhole(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.FanficWhole, error)
	}

	fanficRepository struct {
		db *sql.DB
		dao.FanficDAO
		comments CommentRepository
	}
)

func NewFanficRepo(database *sql.DB, fanficDAO dao.FanficDAO, comments CommentRepository) FanficRepository {
	return &fanficRepository{db: database, FanficDAO: fanficDAO, comments: comments}
}

func (r *fanficRepository) CreateWithDetails(ctx context.Context, s spec.NewFanfic, tx ...*sql.Tx) (uuid.UUID, error) {
	var created uuid.UUID

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		var err error
		created, err = r.FanficDAO.Create(ctx, s, tx)
		if err != nil {
			return err
		}

		if err := r.FanficDAO.ReplaceRelations(ctx, created, s.Relations, tx); err != nil {
			return err
		}

		if s.FirstChapter == nil {
			return nil
		}

		chapter := *s.FirstChapter
		chapter.FanficID = created
		chapter.ChapterNum = 1
		if _, err := r.FanficDAO.CreateChapter(ctx, chapter, tx); err != nil {
			return err
		}

		return r.FanficDAO.UpdateWordCount(ctx, created, tx)
	})
	if err != nil {
		return uuid.Nil, err
	}

	return created, nil
}

func (r *fanficRepository) UpdateWithDetails(ctx context.Context, s spec.FanficUpdate, tx ...*sql.Tx) (bool, error) {
	var firstPublished bool

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		published, err := r.FanficDAO.Update(ctx, s, tx)
		if err != nil {
			return err
		}

		firstPublished = published

		return r.FanficDAO.ReplaceRelations(ctx, s.ID, s.Relations, tx)
	})
	if err != nil {
		return false, err
	}

	return firstPublished, nil
}

func (r *fanficRepository) DeleteFanfic(ctx context.Context, s spec.FanficDelete, tx ...*sql.Tx) ([]string, error) {
	var paths []string

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		coverPaths, err := r.FanficDAO.GetCoverImagePaths(ctx, s.ID, tx)
		if err != nil {
			return err
		}

		commentPaths, err := r.comments.CollectCommentMediaPaths(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: s.ID}, tx)
		if err != nil {
			return err
		}

		collected := append(coverPaths, commentPaths...)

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

		return r.FanficDAO.UpdateWordCount(ctx, s.FanficID, tx)
	})
	if err != nil {
		return uuid.Nil, err
	}

	return created, nil
}

func (r *fanficRepository) UpdateChapterWithCount(ctx context.Context, s spec.ChapterUpdate, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.FanficDAO.UpdateChapter(ctx, s, tx); err != nil {
			return err
		}

		return r.FanficDAO.UpdateWordCount(ctx, s.FanficID, tx)
	})
}

func (r *fanficRepository) DeleteChapterWithCount(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	return db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		place, err := r.FanficDAO.GetChapterPlace(ctx, id, tx)
		if err != nil {
			return err
		}

		if err := r.FanficDAO.DeleteChapter(ctx, id, tx); err != nil {
			return err
		}

		return r.FanficDAO.UpdateWordCount(ctx, place.FanficID, tx)
	})
}

func (r *fanficRepository) RecordView(ctx context.Context, s spec.ViewRecord, tx ...*sql.Tx) (bool, error) {
	var inserted bool

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		ok, err := r.FanficDAO.RecordView(ctx, s, tx)
		if err != nil {
			return err
		}

		if !ok {
			return nil
		}

		if err := r.FanficDAO.IncrementViewCount(ctx, s.TargetID, tx); err != nil {
			return err
		}

		inserted = true

		return nil
	})
	if err != nil {
		return false, err
	}

	return inserted, nil
}

func (r *fanficRepository) LoadWhole(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.FanficWhole, error) {
	var whole *model.FanficWhole

	err := db.WithReadTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		row, err := r.GetByID(ctx, id, tx)
		if err != nil || row == nil {
			return err
		}

		relations, err := r.GetRelationsBatch(ctx, []uuid.UUID{id}, tx)
		if err != nil {
			return err
		}

		chapters, err := r.ListChapterBodies(ctx, id, tx)
		if err != nil {
			return err
		}

		whole = &model.FanficWhole{Row: row, Relations: relations, Chapters: chapters}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return whole, nil
}
