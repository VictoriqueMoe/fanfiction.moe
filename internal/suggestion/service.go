package suggestion

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
)

type (
	Service interface {
		List(ctx context.Context, status string, page bounds.Page) (*dto.SuggestionListResponse, error)
		Get(ctx context.Context, id uuid.UUID) (*dto.SuggestionResponse, error)
		Create(ctx context.Context, authorID uuid.UUID, req dto.SuggestionRequest) (uuid.UUID, error)
		Update(ctx context.Context, actorID, id uuid.UUID, req dto.SuggestionRequest) error
		SetStatus(ctx context.Context, actorID, id uuid.UUID, status string) error

		ListComments(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		ListCommentLikers(ctx context.Context, id, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
		CreateComment(ctx context.Context, id, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
	}

	service struct {
		repo          repository.SuggestionRepository
		auditRepo     repository.AuditLogRepository
		authzSvc      authz.Service
		notifSvc      notification.Service
		commentSvc    comment.Service
		contentFilter *contentfilter.Manager
	}
)

const (
	madeAction = "made a suggestion"
	doneActor  = "An admin"
	doneAction = "marked your suggestion as done"
)

func NewService(
	repo repository.SuggestionRepository,
	auditRepo repository.AuditLogRepository,
	authzSvc authz.Service,
	notifSvc notification.Service,
	commentSvc comment.Service,
	contentFilter *contentfilter.Manager,
) Service {
	return &service{
		repo:          repo,
		auditRepo:     auditRepo,
		authzSvc:      authzSvc,
		notifSvc:      notifSvc,
		commentSvc:    commentSvc,
		contentFilter: contentFilter,
	}
}

func (s *service) ListComments(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	if _, err := s.suggestion(ctx, id); err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, spec.CommentTarget{Kind: spec.CommentKindSuggestion, ID: id}, viewerID, page)
}

func (s *service) ListCommentLikers(ctx context.Context, id, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	if _, err := s.suggestion(ctx, id); err != nil {
		return nil, err
	}

	return s.commentSvc.Likers(ctx, spec.CommentTarget{Kind: spec.CommentKindSuggestion, ID: id}, commentID, viewerID, page)
}

func (s *service) CreateComment(ctx context.Context, id, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	if _, err := s.suggestion(ctx, id); err != nil {
		return uuid.Nil, err
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindSuggestion, ID: id}, userID, req, files)
}

func toResponse(row model.Suggestion) dto.SuggestionResponse {
	response := dto.SuggestionResponse{
		ID: row.ID,
		Author: dto.UserResponse{
			ID:          row.Author.ID,
			Username:    row.Author.Username,
			DisplayName: row.Author.DisplayName,
			AvatarURL:   row.Author.AvatarURL,
			Role:        role.Role(row.Author.Role),
		},
		Body:         row.Body,
		Status:       row.Status,
		CommentCount: row.CommentCount,
		CreatedAt:    row.CreatedAt.UTC().Format(time.RFC3339),
	}

	if row.ResolvedAt != nil {
		response.ResolvedAt = new(row.ResolvedAt.UTC().Format(time.RFC3339))
	}

	if row.EditedAt != nil {
		response.EditedAt = new(row.EditedAt.UTC().Format(time.RFC3339))
	}

	return response
}

func listedStatus(raw string) string {
	switch raw {
	case model.SuggestionOpen, model.SuggestionDone, model.SuggestionArchived:
		return raw
	default:
		return ""
	}
}

func (s *service) List(ctx context.Context, status string, page bounds.Page) (*dto.SuggestionListResponse, error) {
	rows, total, err := s.repo.List(ctx, spec.SuggestionPage{Status: listedStatus(status), Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	suggestions := make([]dto.SuggestionResponse, 0, len(rows))
	for _, row := range rows {
		suggestions = append(suggestions, toResponse(row))
	}

	return &dto.SuggestionListResponse{Suggestions: suggestions, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) suggestion(ctx context.Context, id uuid.UUID) (*model.Suggestion, error) {
	row, err := s.repo.Get(ctx, id)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrNotFound
	}

	return row, err
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*dto.SuggestionResponse, error) {
	row, err := s.suggestion(ctx, id)
	if err != nil {
		return nil, err
	}

	return new(toResponse(*row)), nil
}

func (s *service) Create(ctx context.Context, authorID uuid.UUID, req dto.SuggestionRequest) (uuid.UUID, error) {
	body, ok := richtext.Simple.Clean(req.Body, richtext.MaxBytes)
	if !ok {
		return uuid.Nil, ErrBodyTooLong
	}
	if body == "" {
		return uuid.Nil, ErrEmptyBody
	}

	if err := s.contentFilter.Check(ctx, body, richtext.PlainText(body)); err != nil {
		return uuid.Nil, err
	}

	id, err := s.repo.Create(ctx, spec.NewSuggestion{AuthorID: authorID, Body: body})
	if err != nil {
		return uuid.Nil, err
	}

	go s.tellAdmins(context.WithoutCancel(ctx), id)

	return id, nil
}

func (s *service) Update(ctx context.Context, actorID, id uuid.UUID, req dto.SuggestionRequest) error {
	body, ok := richtext.Simple.Clean(req.Body, richtext.MaxBytes)
	if !ok {
		return ErrBodyTooLong
	}
	if body == "" {
		return ErrEmptyBody
	}

	current, err := s.suggestion(ctx, id)
	if err != nil {
		return err
	}
	if current.Author.ID != actorID {
		return ErrNotAuthor
	}

	if err := s.contentFilter.Check(ctx, body, richtext.PlainText(body)); err != nil {
		return err
	}

	return s.repo.Update(ctx, spec.SuggestionEdit{ID: id, Body: body})
}

func (s *service) tellAdmins(ctx context.Context, id uuid.UUID) {
	reference := notification.Reference{Kind: notification.KindSuggestion, EntityID: id}
	target, err := reference.Resolve()
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("suggestion: admins not told")
		return
	}

	made, err := s.repo.Get(ctx, id)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("suggestion: admins not told")
		return
	}

	admins, err := s.authzSvc.UsersWithPermission(ctx, authz.PermManageSettings)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("suggestion: could not find admins to tell")
		return
	}

	words := richtext.PlainText(made.Body)
	params := make([]dto.NotifyParams, 0, len(admins))
	for _, adminID := range admins {
		if adminID == made.Author.ID {
			continue
		}

		params = append(params, dto.NotifyParams{
			RecipientID:   adminID,
			Type:          dto.NotifSuggestionMade,
			ReferenceID:   id,
			ReferenceType: target.ReferenceType(reference),
			ActorID:       made.Author.ID,
			Message:       words,
			EmailActor:    cmp.Or(strings.TrimSpace(made.Author.DisplayName), made.Author.Username),
			EmailAction:   madeAction,
			EmailTitle:    words,
			EmailLink:     target.LinkURL(reference),
		})
	}

	s.notifSvc.NotifyMany(ctx, params)
}

func (s *service) SetStatus(ctx context.Context, actorID, id uuid.UUID, status string) error {
	if status != model.SuggestionDone && status != model.SuggestionArchived {
		return ErrUnknownStatus
	}

	current, err := s.suggestion(ctx, id)
	if err != nil {
		return err
	}

	if current.Status == status {
		return nil
	}

	if err := s.repo.SetStatus(ctx, spec.SuggestionStatusChange{ID: id, Status: status, ResolvedBy: actorID}); err != nil {
		return err
	}

	if err := s.auditRepo.Create(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionSuggestionStatus,
		TargetType: audit.TargetSuggestion,
		TargetID:   id.String(),
		Details:    fmt.Sprintf("status=%s -> %s", current.Status, status),
	}); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(audit.ActionSuggestionStatus)).Msg("failed to write audit log")
	}

	if status == model.SuggestionDone {
		go s.tellAuthor(context.WithoutCancel(ctx), actorID, current.Author.ID, id)
	}

	return nil
}

func (s *service) tellAuthor(ctx context.Context, actorID, authorID, id uuid.UUID) {
	reference := notification.Reference{Kind: notification.KindSuggestion, EntityID: id}
	target, err := reference.Resolve()
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("suggestion: author not told")
		return
	}

	if err := s.notifSvc.Notify(ctx, dto.NotifyParams{
		RecipientID:   authorID,
		Type:          dto.NotifSuggestionDone,
		ReferenceID:   id,
		ReferenceType: target.ReferenceType(reference),
		ActorID:       actorID,
		EmailActor:    doneActor,
		EmailAction:   doneAction,
		EmailLink:     target.LinkURL(reference),
	}); err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("suggestion: author not told")
	}
}
