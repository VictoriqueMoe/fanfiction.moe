package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	AnnouncementDAO interface {
		List(ctx context.Context, s spec.AnnouncementPage, tx ...*sql.Tx) ([]model.Announcement, int, error)
		Get(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Announcement, error)
		Latest(ctx context.Context, tx ...*sql.Tx) (*model.Announcement, error)
		Create(ctx context.Context, s spec.NewAnnouncement, tx ...*sql.Tx) (uuid.UUID, error)
		Update(ctx context.Context, s spec.AnnouncementUpdate, tx ...*sql.Tx) error
		SetPinned(ctx context.Context, s spec.AnnouncementPin, tx ...*sql.Tx) error
		Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
	}

	announcementDAO struct {
		db *sql.DB
	}

	announcementRow = sqlcgen.GetAnnouncementRow
)

func toAnnouncement(row announcementRow) *model.Announcement {
	announcement := &model.Announcement{
		ID:           row.ID,
		Title:        row.Title,
		Body:         row.Body,
		Pinned:       row.Pinned,
		CommentCount: int(row.CommentCount),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}

	if row.AuthorID != nil {
		announcement.Author = &model.UserSummary{
			ID:          *row.AuthorID,
			Username:    row.AuthorUsername,
			DisplayName: row.AuthorDisplayName,
			AvatarURL:   row.AuthorAvatarUrl,
			Role:        row.AuthorRole,
		}
	}

	return announcement
}

func (r *announcementDAO) List(ctx context.Context, s spec.AnnouncementPage, tx ...*sql.Tx) ([]model.Announcement, int, error) {
	rows, err := genQueries(r.db, tx).ListAnnouncements(ctx, sqlcgen.ListAnnouncementsParams{RowLimit: int32(s.Limit), RowOffset: int32(s.Offset)})
	if err != nil {
		return nil, 0, fmt.Errorf("list announcements: %w", err)
	}

	total := 0
	announcements := make([]model.Announcement, 0, len(rows))
	for _, row := range rows {
		total = int(row.Total)
		announcements = append(announcements, *toAnnouncement(announcementRow{
			ID:                row.ID,
			AuthorID:          row.AuthorID,
			Title:             row.Title,
			Body:              row.Body,
			Pinned:            row.Pinned,
			CreatedAt:         row.CreatedAt,
			UpdatedAt:         row.UpdatedAt,
			AuthorUsername:    row.AuthorUsername,
			AuthorDisplayName: row.AuthorDisplayName,
			AuthorAvatarUrl:   row.AuthorAvatarUrl,
			AuthorRole:        row.AuthorRole,
			CommentCount:      row.CommentCount,
		}))
	}

	return announcements, total, nil
}

func (r *announcementDAO) Get(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Announcement, error) {
	row, err := genQueries(r.db, tx).GetAnnouncement(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, daoerr.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get announcement: %w", err)
	}

	return toAnnouncement(row), nil
}

func (r *announcementDAO) Latest(ctx context.Context, tx ...*sql.Tx) (*model.Announcement, error) {
	row, err := genQueries(r.db, tx).GetLatestAnnouncement(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, daoerr.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get latest announcement: %w", err)
	}

	return toAnnouncement(announcementRow(row)), nil
}

func (r *announcementDAO) Create(ctx context.Context, s spec.NewAnnouncement, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateAnnouncement(ctx, sqlcgen.CreateAnnouncementParams{AuthorID: &s.AuthorID, Title: s.Title, Body: s.Body})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create announcement: %w", err)
	}

	return id, nil
}

func (r *announcementDAO) Update(ctx context.Context, s spec.AnnouncementUpdate, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateAnnouncement(ctx, sqlcgen.UpdateAnnouncementParams{ID: s.ID, Title: s.Title, Body: s.Body})
	if err != nil {
		return fmt.Errorf("update announcement: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update announcement %s: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *announcementDAO) SetPinned(ctx context.Context, s spec.AnnouncementPin, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).SetAnnouncementPinned(ctx, sqlcgen.SetAnnouncementPinnedParams{ID: s.ID, Pinned: s.Pinned})
	if err != nil {
		return fmt.Errorf("pin announcement: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("pin announcement %s: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *announcementDAO) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	deleted, err := genQueries(r.db, tx).DeleteAnnouncement(ctx, id)
	if err != nil {
		return fmt.Errorf("delete announcement: %w", err)
	}

	if deleted == 0 {
		return fmt.Errorf("delete announcement %s: %w", id, daoerr.ErrNotFound)
	}

	return nil
}
