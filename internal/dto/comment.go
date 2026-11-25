package dto

import (
	"github.com/google/uuid"
)

type (
	CommentResponse struct {
		ID        uuid.UUID         `json:"id"`
		ParentID  *uuid.UUID        `json:"parent_id,omitempty"`
		Author    *UserResponse     `json:"author,omitempty"`
		Body      string            `json:"body"`
		Media     []MediaResponse   `json:"media"`
		LikeCount int               `json:"like_count"`
		UserLiked bool              `json:"user_liked"`
		IsAuthor  bool              `json:"is_author"`
		Replies   []CommentResponse `json:"replies,omitempty"`
		CreatedAt string            `json:"created_at"`
		UpdatedAt *string           `json:"updated_at,omitempty"`
	}

	CommentListResponse struct {
		Comments []CommentResponse `json:"comments"`
		Total    int               `json:"total"`
		Limit    int               `json:"limit"`
		Offset   int               `json:"offset"`
	}

	CommentLikerListResponse struct {
		Likers []UserResponse `json:"likers"`
		Total  int            `json:"total"`
		Limit  int            `json:"limit"`
		Offset int            `json:"offset"`
	}

	CreateCommentRequest struct {
		ParentID *uuid.UUID `json:"parent_id"`
		Body     string     `json:"body"`
	}

	UpdateCommentRequest struct {
		Body string `json:"body"`
	}
)
