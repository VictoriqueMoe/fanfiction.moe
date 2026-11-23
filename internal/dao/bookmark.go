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
)

type (
	BookmarkDAO interface {
		Upsert(ctx context.Context, s spec.BookmarkUpsert, tx ...*sql.Tx) error
		Delete(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (bool, error)
		Get(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (*model.Bookmark, error)
		ListByUser(ctx context.Context, s spec.BookmarkPage, tx ...*sql.Tx) (bookmarks []model.Bookmark, total, hidden int, err error)
	}

	bookmarkDAO struct {
		db *sql.DB
	}
)

func toBookmark(row sqlcgen.Bookmark) model.Bookmark {
	return model.Bookmark{
		UserID:    row.UserID,
		FanficID:  row.FanficID,
		Notes:     row.Notes,
		IsPrivate: row.IsPrivate,
		IsRec:     row.IsRec,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *bookmarkDAO) Upsert(ctx context.Context, s spec.BookmarkUpsert, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).UpsertBookmark(ctx, sqlcgen.UpsertBookmarkParams{
		UserID:    s.UserID,
		FanficID:  s.FanficID,
		Notes:     s.Notes,
		IsPrivate: s.IsPrivate,
		IsRec:     s.IsRec,
	})
	if err != nil {
		return fmt.Errorf("save bookmark: %w", err)
	}

	return nil
}

func (r *bookmarkDAO) Delete(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (bool, error) {
	removed, err := genQueries(r.db, tx).DeleteBookmark(ctx, sqlcgen.DeleteBookmarkParams{UserID: s.UserID, FanficID: s.FanficID})
	if err != nil {
		return false, fmt.Errorf("delete bookmark: %w", err)
	}

	return removed > 0, nil
}

func (r *bookmarkDAO) Get(ctx context.Context, s spec.FanficUserRef, tx ...*sql.Tx) (*model.Bookmark, error) {
	row, err := genQueries(r.db, tx).GetBookmark(ctx, sqlcgen.GetBookmarkParams{UserID: s.UserID, FanficID: s.FanficID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, daoerr.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get bookmark: %w", err)
	}

	bookmark := toBookmark(row)

	return &bookmark, nil
}

func (r *bookmarkDAO) ListByUser(ctx context.Context, s spec.BookmarkPage, tx ...*sql.Tx) ([]model.Bookmark, int, int, error) {
	page := bounds.NewPage(s.Limit, s.Offset)
	queries := genQueries(r.db, tx)

	counted, err := queries.CountUserBookmarks(ctx, sqlcgen.CountUserBookmarksParams{
		UserID:         s.UserID,
		IncludePrivate: s.IncludePrivate,
		ViewerID:       s.Reader.ID,
		HidesMature:    s.Reader.HidesMature,
		Blocked:        orEmpty(s.ExcludeUserIDs),
		Search:         s.Search,
		SearchPrefix:   dynamicsql.PrefixQuery(s.Search),
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("count bookmarks: %w", err)
	}

	rows, err := queries.ListUserBookmarks(ctx, sqlcgen.ListUserBookmarksParams{
		UserID:         s.UserID,
		IncludePrivate: s.IncludePrivate,
		ViewerID:       s.Reader.ID,
		HidesMature:    s.Reader.HidesMature,
		Blocked:        orEmpty(s.ExcludeUserIDs),
		Search:         s.Search,
		SearchPrefix:   dynamicsql.PrefixQuery(s.Search),
		RowLimit:       int32(page.Limit()),
		RowOffset:      int32(page.Offset()),
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("list bookmarks: %w", err)
	}

	bookmarks := make([]model.Bookmark, 0, len(rows))
	for _, row := range rows {
		bookmarks = append(bookmarks, toBookmark(row))
	}

	return bookmarks, int(counted.Shown), int(counted.Hidden), nil
}
