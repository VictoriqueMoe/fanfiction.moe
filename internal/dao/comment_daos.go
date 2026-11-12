package dao

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	CommentDAO interface {
		CreateComment(ctx context.Context, s spec.NewComment, tx ...*sql.Tx) (*model.Comment, error)
		UpdateComment(ctx context.Context, s spec.CommentUpdate, tx ...*sql.Tx) error
		DeleteComment(ctx context.Context, s spec.CommentDeletion, tx ...*sql.Tx) error
		GetComments(ctx context.Context, q spec.CommentQuery, tx ...*sql.Tx) ([]model.Comment, int, error)
		GetCommentByID(ctx context.Context, r spec.CommentRef, tx ...*sql.Tx) (*model.Comment, error)
		GetTargetOwnerID(ctx context.Context, t spec.CommentTarget, tx ...*sql.Tx) (uuid.UUID, error)
		GetCommentMediaDir(kind spec.CommentKind) (string, error)
		LikeComment(ctx context.Context, s spec.CommentLike, tx ...*sql.Tx) error
		UnlikeComment(ctx context.Context, s spec.CommentLike, tx ...*sql.Tx) error
		GetCommentLikedByBatch(ctx context.Context, s spec.CommentLikedByBatch, tx ...*sql.Tx) (map[uuid.UUID][]model.UserSummary, error)
		AddCommentMedia(ctx context.Context, s spec.NewCommentMedia, tx ...*sql.Tx) (int64, error)
		GetCommentMedia(ctx context.Context, r spec.CommentRef, tx ...*sql.Tx) ([]model.Media, error)
		GetCommentMediaBatch(ctx context.Context, s spec.CommentMediaBatch, tx ...*sql.Tx) (map[uuid.UUID][]model.Media, error)
		CollectCommentMediaPaths(ctx context.Context, t spec.CommentTarget, tx ...*sql.Tx) ([]string, error)
		CollectSingleCommentMediaPaths(ctx context.Context, r spec.CommentRef, tx ...*sql.Tx) ([]string, error)
		DeleteAllComments(ctx context.Context, t spec.CommentTarget, tx ...*sql.Tx) error
	}
)
