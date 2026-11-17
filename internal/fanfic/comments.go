package fanfic

import (
	"context"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
)

func (s *service) ListComments(ctx context.Context, fanficID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	if _, err := s.loadReadable(ctx, fanficID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: fanficID}, viewerID, page)
}

func (s *service) ListCommentLikers(ctx context.Context, fanficID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	if _, err := s.loadReadable(ctx, fanficID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Likers(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: fanficID}, commentID, viewerID, page)
}

func (s *service) CreateComment(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	fanfic, err := s.loadReadable(ctx, fanficID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if fanfic.Status == model.FanficStatusDraft {
		return uuid.Nil, ErrNotFound
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: fanficID}, userID, req, files)
}

func (s *service) ListChapterComments(ctx context.Context, chapterID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	if _, err := s.readableChapter(ctx, chapterID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, viewerID, page)
}

func (s *service) ListChapterCommentLikers(ctx context.Context, chapterID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	if _, err := s.readableChapter(ctx, chapterID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Likers(ctx, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, commentID, viewerID, page)
}

func (s *service) CreateChapterComment(ctx context.Context, chapterID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	ref, err := s.readableChapter(ctx, chapterID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if ref.Status == model.FanficStatusDraft {
		return uuid.Nil, ErrNotFound
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, userID, req, files)
}
