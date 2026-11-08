package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dao/dynamicsql"
	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	SeriesDAO interface {
		Create(ctx context.Context, s spec.NewSeries, tx ...*sql.Tx) (uuid.UUID, error)
		Update(ctx context.Context, s spec.SeriesUpdate, tx ...*sql.Tx) error
		Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error
		Get(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Series, error)
		ListByUser(ctx context.Context, s spec.SeriesListing, tx ...*sql.Tx) ([]model.Series, int, error)
		ListFanficIDs(ctx context.Context, seriesID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		ListPlaces(ctx context.Context, s spec.SeriesPlacesLookup, tx ...*sql.Tx) ([]model.SeriesPlace, error)
		Append(ctx context.Context, s spec.SeriesFanficRef, tx ...*sql.Tx) (bool, error)
		Remove(ctx context.Context, s spec.SeriesFanficRef, tx ...*sql.Tx) (bool, error)
		Renumber(ctx context.Context, seriesID uuid.UUID, tx ...*sql.Tx) error
		SetPosition(ctx context.Context, s spec.SeriesFanficRef, position int, tx ...*sql.Tx) error
		Touch(ctx context.Context, seriesID uuid.UUID, tx ...*sql.Tx) error
	}

	seriesDAO struct {
		db *sql.DB
	}
)

func (r *seriesDAO) Create(ctx context.Context, s spec.NewSeries, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateSeries(ctx, sqlcgen.CreateSeriesParams{
		UserID:     s.UserID,
		Title:      s.Title,
		Summary:    s.Summary,
		IsComplete: s.IsComplete,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create series: %w", err)
	}

	return id, nil
}

func (r *seriesDAO) Update(ctx context.Context, s spec.SeriesUpdate, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateSeries(ctx, sqlcgen.UpdateSeriesParams{
		ID:         s.ID,
		Title:      s.Title,
		Summary:    s.Summary,
		IsComplete: s.IsComplete,
	})
	if err != nil {
		return fmt.Errorf("update series: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update series %s: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *seriesDAO) Delete(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) error {
	deleted, err := genQueries(r.db, tx).DeleteSeries(ctx, id)
	if err != nil {
		return fmt.Errorf("delete series: %w", err)
	}

	if deleted == 0 {
		return fmt.Errorf("delete series %s: %w", id, daoerr.ErrNotFound)
	}

	return nil
}

func (r *seriesDAO) Get(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Series, error) {
	row, err := genQueries(r.db, tx).GetSeries(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, daoerr.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get series: %w", err)
	}

	return &model.Series{
		ID:         row.ID,
		Author:     model.UserSummary{ID: row.UserID, Username: row.Username, DisplayName: row.DisplayName},
		Title:      row.Title,
		Summary:    row.Summary,
		IsComplete: row.IsComplete,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}, nil
}

func (r *seriesDAO) ListByUser(ctx context.Context, s spec.SeriesListing, tx ...*sql.Tx) ([]model.Series, int, error) {
	page := bounds.NewPage(s.Limit, s.Offset)
	rows, err := genQueries(r.db, tx).ListUserSeries(ctx, sqlcgen.ListUserSeriesParams{
		UserID:       s.UserID,
		ViewerID:     s.ViewerID,
		SignedIn:     s.SignedIn,
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
		RowLimit:     int32(page.Limit()),
		RowOffset:    int32(page.Offset()),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list series: %w", err)
	}

	total := 0
	series := make([]model.Series, 0, len(rows))
	for _, row := range rows {
		total = int(row.Total)
		series = append(series, model.Series{
			ID:         row.ID,
			Author:     model.UserSummary{ID: row.UserID, Username: row.Username, DisplayName: row.DisplayName},
			Title:      row.Title,
			Summary:    row.Summary,
			IsComplete: row.IsComplete,
			CreatedAt:  row.CreatedAt,
			UpdatedAt:  row.UpdatedAt,
			StoryCount: int(row.StoryCount),
		})
	}

	return series, total, nil
}

func (r *seriesDAO) ListFanficIDs(ctx context.Context, seriesID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListSeriesFanficIDs(ctx, seriesID)
	if err != nil {
		return nil, fmt.Errorf("list series stories: %w", err)
	}

	return ids, nil
}

func (r *seriesDAO) ListPlaces(ctx context.Context, s spec.SeriesPlacesLookup, tx ...*sql.Tx) ([]model.SeriesPlace, error) {
	rows, err := genQueries(r.db, tx).ListFanficSeries(ctx, sqlcgen.ListFanficSeriesParams{FanficID: s.FanficID, ViewerID: s.ViewerID, SignedIn: s.SignedIn})
	if err != nil {
		return nil, fmt.Errorf("list story series: %w", err)
	}

	places := make([]model.SeriesPlace, 0, len(rows))
	for _, row := range rows {
		places = append(places, model.SeriesPlace{
			SeriesID:  row.ID,
			Title:     row.Title,
			Position:  int(row.Position),
			PartCount: int(row.PartCount),
		})
	}

	return places, nil
}

func (r *seriesDAO) Append(ctx context.Context, s spec.SeriesFanficRef, tx ...*sql.Tx) (bool, error) {
	added, err := genQueries(r.db, tx).AppendSeriesFanfic(ctx, sqlcgen.AppendSeriesFanficParams{
		SeriesID: s.SeriesID,
		FanficID: s.FanficID,
	})
	if err != nil {
		return false, fmt.Errorf("add story to series: %w", err)
	}

	return added > 0, nil
}

func (r *seriesDAO) Remove(ctx context.Context, s spec.SeriesFanficRef, tx ...*sql.Tx) (bool, error) {
	removed, err := genQueries(r.db, tx).RemoveSeriesFanfic(ctx, sqlcgen.RemoveSeriesFanficParams{
		SeriesID: s.SeriesID,
		FanficID: s.FanficID,
	})
	if err != nil {
		return false, fmt.Errorf("remove story from series: %w", err)
	}

	return removed > 0, nil
}

func (r *seriesDAO) Renumber(ctx context.Context, seriesID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).RenumberSeries(ctx, seriesID); err != nil {
		return fmt.Errorf("renumber series: %w", err)
	}

	return nil
}

func (r *seriesDAO) SetPosition(ctx context.Context, s spec.SeriesFanficRef, position int, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).SetSeriesFanficPosition(ctx, sqlcgen.SetSeriesFanficPositionParams{
		SeriesID: s.SeriesID,
		FanficID: s.FanficID,
		Position: int32(position),
	})
	if err != nil {
		return fmt.Errorf("move story in series: %w", err)
	}

	return nil
}

func (r *seriesDAO) Touch(ctx context.Context, seriesID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).TouchSeries(ctx, seriesID); err != nil {
		return fmt.Errorf("touch series: %w", err)
	}

	return nil
}
