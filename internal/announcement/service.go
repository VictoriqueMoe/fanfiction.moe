package announcement

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/mention"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/text"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
)

type (
	Service interface {
		List(ctx context.Context, page bounds.Page) (*dto.AnnouncementListResponse, error)
		Get(ctx context.Context, id uuid.UUID) (*dto.AnnouncementResponse, error)
		Latest(ctx context.Context) (*dto.AnnouncementLatestResponse, error)
		Create(ctx context.Context, actorID uuid.UUID, req dto.AnnouncementRequest) (uuid.UUID, error)
		Update(ctx context.Context, actorID, id uuid.UUID, req dto.AnnouncementRequest) error
		Delete(ctx context.Context, actorID, id uuid.UUID) error
		SetPinned(ctx context.Context, actorID, id uuid.UUID, pinned bool) error

		ListComments(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		ListCommentLikers(ctx context.Context, id, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
		CreateComment(ctx context.Context, id, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
	}

	service struct {
		repo       repository.AnnouncementRepository
		auditRepo  repository.AuditLogRepository
		commentSvc comment.Service
		mentionSvc mention.Service
		hub        *ws.Hub
	}
)

const (
	maxTitleRunes          = 200
	maxBodyBytes           = 1 << 20
	excerptRunes           = 300
	messageNewAnnouncement = "new_announcement"
)

func NewService(
	repo repository.AnnouncementRepository,
	auditRepo repository.AuditLogRepository,
	commentSvc comment.Service,
	mentionSvc mention.Service,
	hub *ws.Hub,
) Service {
	return &service{
		repo:       repo,
		auditRepo:  auditRepo,
		commentSvc: commentSvc,
		mentionSvc: mentionSvc,
		hub:        hub,
	}
}

func toResponse(row model.Announcement) (dto.AnnouncementResponse, error) {
	words, err := richtext.MarkdownText(row.Body)
	if err != nil {
		return dto.AnnouncementResponse{}, fmt.Errorf("excerpt of announcement %s: %w", row.ID, err)
	}

	response := dto.AnnouncementResponse{
		ID:           row.ID,
		Title:        row.Title,
		Body:         row.Body,
		Excerpt:      text.ClampRunes(words, excerptRunes),
		Pinned:       row.Pinned,
		CommentCount: row.CommentCount,
		CreatedAt:    row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    row.UpdatedAt.UTC().Format(time.RFC3339),
	}

	if row.Author != nil {
		response.Author = &dto.UserResponse{
			ID:          row.Author.ID,
			Username:    row.Author.Username,
			DisplayName: row.Author.DisplayName,
			AvatarURL:   row.Author.AvatarURL,
			Role:        role.Role(row.Author.Role),
		}
	}

	return response, nil
}

func (s *service) List(ctx context.Context, page bounds.Page) (*dto.AnnouncementListResponse, error) {
	rows, total, err := s.repo.List(ctx, spec.AnnouncementPage{Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	announcements := make([]dto.AnnouncementResponse, 0, len(rows))
	for _, row := range rows {
		response, err := toResponse(row)
		if err != nil {
			return nil, err
		}

		announcements = append(announcements, response)
	}

	return &dto.AnnouncementListResponse{Announcements: announcements, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) announcement(ctx context.Context, id uuid.UUID) (*model.Announcement, error) {
	row, err := s.repo.Get(ctx, id)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrNotFound
	}

	return row, err
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*dto.AnnouncementResponse, error) {
	row, err := s.announcement(ctx, id)
	if err != nil {
		return nil, err
	}

	response, err := toResponse(*row)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (s *service) Latest(ctx context.Context) (*dto.AnnouncementLatestResponse, error) {
	row, err := s.repo.Latest(ctx)
	if errors.Is(err, daoerr.ErrNotFound) {
		return &dto.AnnouncementLatestResponse{}, nil
	}

	if err != nil {
		return nil, err
	}

	response, err := toResponse(*row)
	if err != nil {
		return nil, err
	}

	return &dto.AnnouncementLatestResponse{Announcement: &response}, nil
}

func checkAnnouncement(req dto.AnnouncementRequest) (string, string, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return "", "", ErrEmptyTitle
	}

	if utf8.RuneCountInString(title) > maxTitleRunes {
		return "", "", ErrTitleTooLong
	}

	body := strings.TrimSpace(req.Body)
	if body == "" {
		return "", "", ErrEmptyBody
	}

	if len(body) > maxBodyBytes {
		return "", "", ErrBodyTooLong
	}

	return title, body, nil
}

func (s *service) writeAudit(ctx context.Context, entry audit.NewEntry) {
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
}

func (s *service) Create(ctx context.Context, actorID uuid.UUID, req dto.AnnouncementRequest) (uuid.UUID, error) {
	title, body, err := checkAnnouncement(req)
	if err != nil {
		return uuid.Nil, err
	}

	id, err := s.repo.Create(ctx, spec.NewAnnouncement{AuthorID: actorID, Title: title, Body: body})
	if err != nil {
		return uuid.Nil, err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionAnnouncementCreate,
		TargetType: audit.TargetAnnouncement,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("title=%s", title),
	})

	s.hub.Broadcast(ws.Message{Type: messageNewAnnouncement, Data: dto.AnnouncementPublished{ID: id, Title: title, AuthorID: actorID}})
	s.mentionSvc.NotifyAsync(ctx, notification.Reference{Kind: notification.KindAnnouncement, EntityID: id}, actorID, body)

	return id, nil
}

func (s *service) Update(ctx context.Context, actorID, id uuid.UUID, req dto.AnnouncementRequest) error {
	title, body, err := checkAnnouncement(req)
	if err != nil {
		return err
	}

	current, err := s.announcement(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repo.Update(ctx, spec.AnnouncementUpdate{ID: id, Title: title, Body: body}); err != nil {
		return err
	}

	details := fmt.Sprintf("title=%s", title)
	if current.Title != title {
		details = fmt.Sprintf("title=%s -> %s", current.Title, title)
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionAnnouncementUpdate,
		TargetType: audit.TargetAnnouncement,
		TargetID:   id.String(),
		Details:    details,
	})

	return nil
}

func (s *service) Delete(ctx context.Context, actorID, id uuid.UUID) error {
	current, err := s.announcement(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionAnnouncementDelete,
		TargetType: audit.TargetAnnouncement,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("title=%s", current.Title),
	})

	return nil
}

func (s *service) SetPinned(ctx context.Context, actorID, id uuid.UUID, pinned bool) error {
	current, err := s.announcement(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repo.SetPinned(ctx, spec.AnnouncementPin{ID: id, Pinned: pinned}); err != nil {
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionAnnouncementPin,
		TargetType: audit.TargetAnnouncement,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("title=%s pinned=%t", current.Title, pinned),
	})

	return nil
}

func (s *service) ListComments(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	if _, err := s.announcement(ctx, id); err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, spec.CommentTarget{Kind: spec.CommentKindAnnouncement, ID: id}, viewerID, page)
}

func (s *service) ListCommentLikers(ctx context.Context, id, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	if _, err := s.announcement(ctx, id); err != nil {
		return nil, err
	}

	return s.commentSvc.Likers(ctx, spec.CommentTarget{Kind: spec.CommentKindAnnouncement, ID: id}, commentID, viewerID, page)
}

func (s *service) CreateComment(ctx context.Context, id, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	if _, err := s.announcement(ctx, id); err != nil {
		return uuid.Nil, err
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindAnnouncement, ID: id}, userID, req, files)
}
