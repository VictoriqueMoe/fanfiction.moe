package model

import (
	"github.com/google/uuid"
)

type (
	Comment struct {
		ID           uuid.UUID
		EntityID     string
		ParentID     *uuid.UUID
		Author       UserSummary
		Body         string
		CreatedAt    string
		UpdatedAt    *string
		AuthorBanned bool
		LikeCount    int
		UserLiked    bool
	}

	CommentOwner struct {
		ID        uuid.UUID
		Anonymous bool
	}
)
