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
	SuggestionDAO interface {
		List(ctx context.Context, s spec.SuggestionPage, tx ...*sql.Tx) ([]model.Suggestion, int, error)
		Get(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Suggestion, error)
		Create(ctx context.Context, s spec.NewSuggestion, tx ...*sql.Tx) (uuid.UUID, error)
		Update(ctx context.Context, s spec.SuggestionEdit, tx ...*sql.Tx) error
		SetStatus(ctx context.Context, s spec.SuggestionStatusChange, tx ...*sql.Tx) error
	}

	suggestionDAO struct {
		db *sql.DB
	}

	suggestionRow = sqlcgen.GetSuggestionRow
)

func toSuggestion(row suggestionRow) *model.Suggestion {
	return &model.Suggestion{
		ID: row.ID,
		Author: model.UserSummary{
			ID:          row.AuthorID,
			Username:    row.AuthorUsername,
			DisplayName: row.AuthorDisplayName,
			AvatarURL:   row.AuthorAvatarUrl,
			Role:        row.AuthorRole,
		},
		Body:         row.Body,
		Status:       row.Status,
		CommentCount: int(row.CommentCount),
		ResolvedAt:   nullableTime(row.ResolvedAt),
		EditedAt:     nullableTime(row.EditedAt),
		CreatedAt:    row.CreatedAt,
	}
}

func (r *suggestionDAO) List(ctx context.Context, s spec.SuggestionPage, tx ...*sql.Tx) ([]model.Suggestion, int, error) {
	rows, err := genQueries(r.db, tx).ListSuggestions(ctx, sqlcgen.ListSuggestionsParams{Status: s.Status, RowLimit: int32(s.Limit), RowOffset: int32(s.Offset)})
	if err != nil {
		return nil, 0, fmt.Errorf("list suggestions: %w", err)
	}

	total, err := genQueries(r.db, tx).CountSuggestions(ctx, s.Status)
	if err != nil {
		return nil, 0, fmt.Errorf("count suggestions: %w", err)
	}

	suggestions := make([]model.Suggestion, 0, len(rows))
	for _, row := range rows {
		suggestions = append(suggestions, *toSuggestion(suggestionRow{
			ID:                row.ID,
			AuthorID:          row.AuthorID,
			Body:              row.Body,
			Status:            row.Status,
			ResolvedAt:        row.ResolvedAt,
			EditedAt:          row.EditedAt,
			CreatedAt:         row.CreatedAt,
			AuthorUsername:    row.AuthorUsername,
			AuthorDisplayName: row.AuthorDisplayName,
			AuthorAvatarUrl:   row.AuthorAvatarUrl,
			AuthorRole:        row.AuthorRole,
			CommentCount:      row.CommentCount,
		}))
	}

	return suggestions, int(total), nil
}

func (r *suggestionDAO) Get(ctx context.Context, id uuid.UUID, tx ...*sql.Tx) (*model.Suggestion, error) {
	row, err := genQueries(r.db, tx).GetSuggestion(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, daoerr.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get suggestion: %w", err)
	}

	return toSuggestion(row), nil
}

func (r *suggestionDAO) Create(ctx context.Context, s spec.NewSuggestion, tx ...*sql.Tx) (uuid.UUID, error) {
	id, err := genQueries(r.db, tx).CreateSuggestion(ctx, sqlcgen.CreateSuggestionParams{AuthorID: s.AuthorID, Body: s.Body})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create suggestion: %w", err)
	}

	return id, nil
}

func (r *suggestionDAO) Update(ctx context.Context, s spec.SuggestionEdit, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).UpdateSuggestionBody(ctx, sqlcgen.UpdateSuggestionBodyParams{ID: s.ID, Body: s.Body})
	if err != nil {
		return fmt.Errorf("update suggestion: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("update suggestion %s: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}

func (r *suggestionDAO) SetStatus(ctx context.Context, s spec.SuggestionStatusChange, tx ...*sql.Tx) error {
	updated, err := genQueries(r.db, tx).SetSuggestionStatus(ctx, sqlcgen.SetSuggestionStatusParams{ID: s.ID, Status: s.Status, ResolvedBy: &s.ResolvedBy})
	if err != nil {
		return fmt.Errorf("set suggestion status: %w", err)
	}

	if updated == 0 {
		return fmt.Errorf("set suggestion %s status: %w", s.ID, daoerr.ErrNotFound)
	}

	return nil
}
