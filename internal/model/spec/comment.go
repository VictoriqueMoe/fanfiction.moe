package spec

import (
	"fanfiction.moe/internal/audit"

	"github.com/google/uuid"
)

const (
	CommentKindFanfic    CommentKind = "fanfic_comment"
	CommentKindChapter   CommentKind = "chapter_comment"
	CommentKindUniverse  CommentKind = "universe_comment"
	CommentKindLorePage  CommentKind = "lore_page_comment"
	CommentKindCharacter CommentKind = "character_comment"

	CommentKindAnnouncement CommentKind = "announcement_comment"
	CommentKindSuggestion   CommentKind = "suggestion_comment"
)

type (
	CommentKind string

	CommentTarget struct {
		Kind CommentKind
		ID   uuid.UUID
	}

	CommentRef struct {
		Kind      CommentKind
		CommentID uuid.UUID
	}

	NewComment struct {
		Target   CommentTarget
		ParentID *uuid.UUID
		UserID   uuid.UUID
		Body     string
	}

	CommentQuery struct {
		Target         CommentTarget
		ViewerID       uuid.UUID
		Limit          int
		Offset         int
		ExcludeUserIDs []uuid.UUID
	}

	CommentReplyQuery struct {
		RootIDs        []uuid.UUID
		ViewerID       uuid.UUID
		ExcludeUserIDs []uuid.UUID
	}

	CommentUpdate struct {
		CommentRef
		UserID  uuid.UUID
		Body    string
		AsAdmin bool
	}

	CommentDeletion struct {
		CommentRef
		UserID  uuid.UUID
		AsAdmin bool
	}

	AuditedCommentUpdate struct {
		CommentUpdate
		Audit audit.NewEntry
	}

	AuditedCommentDeletion struct {
		CommentDeletion
		Audit audit.NewEntry
	}

	CommentLike struct {
		CommentRef
		UserID uuid.UUID
	}

	NewCommentMedia struct {
		Kind CommentKind
		NewMedia
	}

	CommentMediaBatch struct {
		Kind       CommentKind
		CommentIDs []uuid.UUID
	}

	CommentLikerPage struct {
		Kind           CommentKind
		CommentID      uuid.UUID
		ExcludeUserIDs []uuid.UUID
		Limit          int
		Offset         int
	}
)
