package dao

import (
	"context"
	"time"

	"github.com/google/uuid"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	commentQuerier interface {
		Create(ctx context.Context, q *sqlcgen.Queries, s spec.NewComment) (*model.Comment, error)
		Update(ctx context.Context, q *sqlcgen.Queries, s spec.CommentUpdate) (int64, error)
		Delete(ctx context.Context, q *sqlcgen.Queries, s spec.CommentDeletion) (int64, error)
		Count(ctx context.Context, q *sqlcgen.Queries, target spec.CommentTarget, exclude []uuid.UUID) (int64, error)
		List(ctx context.Context, q *sqlcgen.Queries, s spec.CommentQuery) ([]model.Comment, error)
		Replies(ctx context.Context, q *sqlcgen.Queries, s spec.CommentReplyQuery) ([]model.Comment, error)
		ByID(ctx context.Context, q *sqlcgen.Queries, id uuid.UUID) (*model.Comment, error)
		Owner(ctx context.Context, q *sqlcgen.Queries, target spec.CommentTarget) (model.CommentOwner, error)
		MediaDir() string
		Like(ctx context.Context, q *sqlcgen.Queries, s spec.CommentLike) error
		Unlike(ctx context.Context, q *sqlcgen.Queries, s spec.CommentLike) error
		Likers(ctx context.Context, q *sqlcgen.Queries, s spec.CommentLikerPage) ([]model.UserSummary, error)
		CountLikers(ctx context.Context, q *sqlcgen.Queries, s spec.CommentLikerPage) (int64, error)
		AddMedia(ctx context.Context, q *sqlcgen.Queries, s spec.NewMedia) (int64, error)
		Media(ctx context.Context, q *sqlcgen.Queries, commentID uuid.UUID) ([]model.Media, error)
		MediaBatch(ctx context.Context, q *sqlcgen.Queries, ids []uuid.UUID) (map[uuid.UUID][]model.Media, error)
		Paths(ctx context.Context, q *sqlcgen.Queries, target spec.CommentTarget) ([]string, error)
		SinglePaths(ctx context.Context, q *sqlcgen.Queries, commentID uuid.UUID) ([]string, error)
		DeleteAll(ctx context.Context, q *sqlcgen.Queries, target spec.CommentTarget) error
	}

	commentCreateRow = sqlcgen.CreateFanficCommentRow
	commentListRow   = sqlcgen.ListFanficCommentsRow
	commentMediaRow  = sqlcgen.GetFanficCommentMediaRow

	commentLikerRow = sqlcgen.ListFanficCommentLikersRow
)

func commentRowFromCreate(row commentCreateRow) model.Comment {
	return model.Comment{
		ID:       row.ID,
		EntityID: row.EntityID,
		ParentID: row.ParentID,
		Author: model.UserSummary{
			ID:          row.UserID,
			Username:    row.Username,
			DisplayName: row.DisplayName,
			AvatarURL:   row.AvatarUrl,
			Role:        row.AuthorRole,
		},
		Body:         row.Body,
		CreatedAt:    row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    nullTimeToStringPtr(row.UpdatedAt),
		AuthorBanned: row.AuthorBanned,
	}
}

func commentRowFromList(row commentListRow) model.Comment {
	out := commentRowFromCreate(commentCreateRow{
		ID:           row.ID,
		EntityID:     row.EntityID,
		ParentID:     row.ParentID,
		UserID:       row.UserID,
		Body:         row.Body,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
		Username:     row.Username,
		DisplayName:  row.DisplayName,
		AvatarUrl:    row.AvatarUrl,
		AuthorRole:   row.AuthorRole,
		AuthorBanned: row.AuthorBanned,
	})

	out.LikeCount = int(row.LikeCount)
	out.UserLiked = row.UserLiked

	return out
}

func userFromCommentLike(row commentLikerRow) model.UserSummary {
	return model.UserSummary{
		ID:          row.ID,
		Username:    row.Username,
		DisplayName: row.DisplayName,
		AvatarURL:   row.AvatarUrl,
		Role:        row.Role,
	}
}

func mediaRowFromComment(row commentMediaRow) model.Media {
	return model.Media{
		ID:        int(row.ID),
		TargetID:  row.CommentID,
		MediaURL:  row.MediaUrl,
		Filename:  row.Filename,
		SortOrder: int(row.SortOrder),
		IsSpoiler: row.IsSpoiler,
	}
}
