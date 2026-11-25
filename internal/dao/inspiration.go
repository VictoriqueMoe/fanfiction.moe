package dao

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	InspirationDAO interface {
		ListLinks(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]model.InspirationLink, error)
		ListInspired(ctx context.Context, s spec.InspiredStoryPage, tx ...*sql.Tx) ([]model.InspirationLink, error)
		CountInspired(ctx context.Context, s spec.InspiredStoryPage, tx ...*sql.Tx) (total, hidden int, err error)
		ListInspiredByIDs(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		Add(ctx context.Context, s spec.FanficInspiration, tx ...*sql.Tx) (bool, error)
		Delete(ctx context.Context, s spec.FanficInspiration, tx ...*sql.Tx) error
	}

	inspirationDAO struct {
		db *sql.DB
	}
)

func (r *inspirationDAO) ListLinks(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]model.InspirationLink, error) {
	rows, err := genQueries(r.db, tx).ListInspirationLinks(ctx, fanficID)
	if err != nil {
		return nil, fmt.Errorf("list inspirations: %w", err)
	}

	links := make([]model.InspirationLink, 0, len(rows))
	for _, row := range rows {
		links = append(links, model.InspirationLink{
			ID:         row.ID,
			Title:      row.Title,
			Author:     model.UserSummary{ID: row.UserID, Username: row.Username, DisplayName: row.DisplayName},
			Status:     row.Status,
			Visibility: row.Visibility,
			Anonymous:  row.Anonymous,
			Direction:  row.Direction,
		})
	}

	return links, nil
}

func (r *inspirationDAO) ListInspired(ctx context.Context, s spec.InspiredStoryPage, tx ...*sql.Tx) ([]model.InspirationLink, error) {
	rows, err := genQueries(r.db, tx).ListInspiredStories(ctx, sqlcgen.ListInspiredStoriesParams{
		FanficID:    s.FanficID,
		ViewerID:    s.Reader.ID,
		HidesMature: s.Reader.HidesMature,
		Languages:   orEmpty(s.Reader.Languages),
		Blocked:     orEmpty(s.ExcludeUserIDs),
		RowLimit:    int32(s.Limit),
		RowOffset:   int32(s.Offset),
	})
	if err != nil {
		return nil, fmt.Errorf("list inspired stories: %w", err)
	}

	links := make([]model.InspirationLink, 0, len(rows))
	for _, row := range rows {
		links = append(links, model.InspirationLink{
			ID:        row.ID,
			Title:     row.Title,
			Author:    model.UserSummary{ID: row.UserID, Username: row.Username, DisplayName: row.DisplayName},
			Anonymous: row.Anonymous,
		})
	}

	return links, nil
}

func (r *inspirationDAO) CountInspired(ctx context.Context, s spec.InspiredStoryPage, tx ...*sql.Tx) (int, int, error) {
	counted, err := genQueries(r.db, tx).CountInspiredStories(ctx, sqlcgen.CountInspiredStoriesParams{
		FanficID:    s.FanficID,
		ViewerID:    s.Reader.ID,
		HidesMature: s.Reader.HidesMature,
		Languages:   orEmpty(s.Reader.Languages),
		Blocked:     orEmpty(s.ExcludeUserIDs),
	})
	if err != nil {
		return 0, 0, fmt.Errorf("count inspired stories: %w", err)
	}

	return int(counted.Shown), int(counted.Hidden), nil
}

func (r *inspirationDAO) ListInspiredByIDs(ctx context.Context, fanficID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListInspiredByIDs(ctx, fanficID)
	if err != nil {
		return nil, fmt.Errorf("list inspirations: %w", err)
	}

	return ids, nil
}

func (r *inspirationDAO) Add(ctx context.Context, s spec.FanficInspiration, tx ...*sql.Tx) (bool, error) {
	added, err := genQueries(r.db, tx).AddInspiration(ctx, sqlcgen.AddInspirationParams{FanficID: s.FanficID, InspiredByID: s.InspiredByID})
	if err != nil {
		return false, fmt.Errorf("add inspiration: %w", err)
	}

	return added > 0, nil
}

func (r *inspirationDAO) Delete(ctx context.Context, s spec.FanficInspiration, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteInspiration(ctx, sqlcgen.DeleteInspirationParams{FanficID: s.FanficID, InspiredByID: s.InspiredByID}); err != nil {
		return fmt.Errorf("remove inspiration: %w", err)
	}

	return nil
}
