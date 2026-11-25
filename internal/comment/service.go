package comment

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/contentfilter"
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
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/utils"

	"github.com/google/uuid"
)

const (
	replyAction     = "replied to your comment"
	likeAction      = "liked your comment"
	commentedAction = "commented on your "
	editedAction    = "edited your comment"
	editedMessage   = "your comment has been edited"
)

var (
	familyNouns = map[string]string{
		"fanfic":       "story",
		"chapter":      "chapter",
		"universe":     "universe",
		"lore":         "lore page",
		"character":    "character",
		"announcement": "announcement",
		"suggestion":   "suggestion",
	}
)

type (
	Service interface {
		Create(ctx context.Context, target spec.CommentTarget, actorID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
		Update(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID, body string) error
		Delete(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID) error
		Like(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID) error
		Unlike(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID) error
		UploadMedia(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID, filename string, fileSize int64, reader io.Reader, isSpoiler bool) (*dto.MediaResponse, error)
		Thread(ctx context.Context, target spec.CommentTarget, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		Likers(ctx context.Context, target spec.CommentTarget, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
	}

	service struct {
		repo          repository.CommentRepository
		userRepo      repository.UserRepository
		authz         authz.Service
		blockSvc      block.Service
		notifSvc      notification.Service
		mentionSvc    mention.Service
		uploadSvc     upload.Service
		settingsSvc   settings.Service
		contentFilter *contentfilter.Manager
	}
)

func NewService(
	repo repository.CommentRepository,
	userRepo repository.UserRepository,
	authzSvc authz.Service,
	blockSvc block.Service,
	notifSvc notification.Service,
	mentionSvc mention.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
	contentFilter *contentfilter.Manager,
) Service {
	return &service{
		repo:          repo,
		userRepo:      userRepo,
		authz:         authzSvc,
		blockSvc:      blockSvc,
		notifSvc:      notifSvc,
		mentionSvc:    mentionSvc,
		uploadSvc:     uploadSvc,
		settingsSvc:   settingsSvc,
		contentFilter: contentFilter,
	}
}

func (s *service) Create(ctx context.Context, target spec.CommentTarget, actorID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	body, ok := richtext.Simple.Clean(req.Body, richtext.MaxBytes)
	if !ok {
		return uuid.Nil, ErrBodyTooLong
	}
	if body == "" && len(files) == 0 {
		return uuid.Nil, ErrEmptyBody
	}

	if body != "" {
		if err := s.contentFilter.Check(ctx, body, richtext.PlainText(body)); err != nil {
			return uuid.Nil, err
		}
	}

	validated, err := upload.ValidateMedia(ctx, s.settingsSvc, files)
	if err != nil {
		return uuid.Nil, err
	}

	owner, err := s.repo.GetTargetOwner(ctx, target)
	if errors.Is(err, daoerr.ErrNotFound) {
		return uuid.Nil, ErrTargetNotFound
	}
	if err != nil {
		return uuid.Nil, err
	}

	if owner.ID != uuid.Nil {
		blocked, err := s.blockSvc.IsBlockedEither(ctx, actorID, owner.ID)
		if err != nil {
			return uuid.Nil, fmt.Errorf("block check: %w", err)
		}
		if blocked {
			return uuid.Nil, block.ErrUserBlocked
		}
	}

	var parent *model.Comment
	if req.ParentID != nil {
		parent, err = s.repo.GetCommentByID(ctx, spec.CommentRef{Kind: target.Kind, CommentID: *req.ParentID})
		if err != nil {
			return uuid.Nil, err
		}
		if parent == nil || parent.EntityID != target.ID.String() {
			return uuid.Nil, ErrParentElsewhere
		}
	}

	mediaDir, err := s.repo.GetCommentMediaDir(target.Kind)
	if err != nil {
		return uuid.Nil, err
	}

	created, err := s.repo.CreateComment(ctx, spec.NewComment{Target: target, ParentID: req.ParentID, UserID: actorID, Body: body})
	if err != nil {
		return uuid.Nil, err
	}

	ref := spec.CommentRef{Kind: target.Kind, CommentID: created.ID}
	if _, err := validated.Save(ctx, s.uploadSvc, s.mediaTarget(ctx, ref, mediaDir)); err != nil {
		rollback := spec.CommentDeletion{CommentRef: ref, UserID: actorID, AsAdmin: true}
		if deleteErr := s.repo.DeleteComment(context.WithoutCancel(ctx), rollback); deleteErr != nil {
			return uuid.Nil, errors.Join(err, fmt.Errorf("roll back comment %s: %w", created.ID, deleteErr))
		}

		return uuid.Nil, err
	}

	reference := toReference(target, created.ID)
	reference.HideActor = owner.Anonymous && owner.ID == actorID
	s.mentionSvc.NotifyAsync(ctx, reference, actorID, body)

	go s.notifyCreated(context.WithoutCancel(ctx), reference, actorID, owner.ID, parent, body)

	return created.ID, nil
}

func (s *service) Update(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID, body string) error {
	body, ok := richtext.Simple.Clean(body, richtext.MaxBytes)
	if !ok {
		return ErrBodyTooLong
	}
	if body == "" {
		return ErrEmptyBody
	}

	if err := s.contentFilter.Check(ctx, body, richtext.PlainText(body)); err != nil {
		return err
	}

	comment, err := s.load(ctx, ref)
	if err != nil {
		return err
	}

	authorID := comment.Author.ID

	update := spec.CommentUpdate{CommentRef: ref, UserID: actorID, Body: body}
	if authorID == actorID {
		return s.repo.UpdateComment(ctx, update)
	}

	if !s.authz.Can(ctx, actorID, authz.PermEditAnyComment) {
		return ErrForbidden
	}

	update.AsAdmin = true
	audited := spec.AuditedCommentUpdate{CommentUpdate: update, Audit: auditEntry(ref, "update_admin", actorID, authorID)}
	if err := s.repo.UpdateCommentWithAudit(ctx, audited); err != nil {
		return err
	}

	go s.notifyEdited(context.WithoutCancel(ctx), ref, comment, actorID)

	return nil
}

func (s *service) Delete(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID) error {
	comment, err := s.load(ctx, ref)
	if err != nil {
		return err
	}

	authorID := comment.Author.ID

	deletion := spec.CommentDeletion{CommentRef: ref, UserID: actorID}
	action := "delete"
	if authorID != actorID {
		if !s.authz.Can(ctx, actorID, authz.PermDeleteAnyComment) {
			return ErrForbidden
		}

		deletion.AsAdmin = true
		action = "delete_admin"
	}

	paths, err := s.repo.DeleteCommentWithAudit(ctx, spec.AuditedCommentDeletion{
		CommentDeletion: deletion,
		Audit:           auditEntry(ref, action, actorID, authorID),
	})
	if err != nil {
		return err
	}

	s.uploadSvc.Delete(paths...)

	return nil
}

func (s *service) Like(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID) error {
	comment, err := s.load(ctx, ref)
	if err != nil {
		return err
	}

	authorID := comment.Author.ID

	blocked, err := s.blockSvc.IsBlockedEither(ctx, actorID, authorID)
	if err != nil {
		return fmt.Errorf("block check: %w", err)
	}
	if blocked {
		return block.ErrUserBlocked
	}

	if err := s.repo.LikeComment(ctx, spec.CommentLike{CommentRef: ref, UserID: actorID}); err != nil {
		return err
	}

	if authorID != actorID {
		go s.notifyLiked(context.WithoutCancel(ctx), ref, comment, actorID)
	}

	return nil
}

func (s *service) Unlike(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID) error {
	return s.repo.UnlikeComment(ctx, spec.CommentLike{CommentRef: ref, UserID: actorID})
}

func (s *service) UploadMedia(ctx context.Context, ref spec.CommentRef, actorID uuid.UUID, filename string, fileSize int64, reader io.Reader, isSpoiler bool) (*dto.MediaResponse, error) {
	comment, err := s.load(ctx, ref)
	if err != nil {
		return nil, err
	}
	if comment.Author.ID != actorID {
		return nil, ErrNotCommentAuthor
	}

	mediaDir, err := s.repo.GetCommentMediaDir(ref.Kind)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.GetCommentMedia(ctx, ref)
	if err != nil {
		return nil, fmt.Errorf("existing comment media: %w", err)
	}

	if err := upload.CheckAttachmentCount(ctx, s.settingsSvc, len(existing)+1); err != nil {
		return nil, err
	}

	sortOrder := len(existing)

	resp, err := s.uploadSvc.SaveAttachment(ctx, mediaDir, filename, fileSize, reader, isSpoiler,
		func(mediaURL, savedName string) (int64, error) {
			return s.repo.AddCommentMedia(ctx, spec.NewCommentMedia{
				Kind:      ref.Kind,
				TargetID:  ref.CommentID,
				MediaURL:  mediaURL,
				Filename:  savedName,
				SortOrder: sortOrder,
				IsSpoiler: isSpoiler,
			})
		},
	)
	if err != nil {
		return nil, err
	}

	resp.SortOrder = sortOrder

	return resp, nil
}

func (s *service) Thread(ctx context.Context, target spec.CommentTarget, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, viewerID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	owner, err := s.repo.GetTargetOwner(ctx, target)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrTargetNotFound
	}
	if err != nil {
		return nil, err
	}

	hidden := s.writerHidden(ctx, owner, viewerID)

	rows, total, err := s.repo.GetComments(ctx, spec.CommentQuery{
		Target:         target,
		ViewerID:       viewerID,
		Limit:          page.Limit(),
		Offset:         page.Offset(),
		ExcludeUserIDs: blockedIDs,
	})
	if err != nil {
		return nil, err
	}

	commentIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		commentIDs = append(commentIDs, row.ID)
	}

	mediaRows, err := s.repo.GetCommentMediaBatch(ctx, spec.CommentMediaBatch{Kind: target.Kind, CommentIDs: commentIDs})
	if err != nil {
		return nil, err
	}

	flat := make([]dto.CommentResponse, len(rows))
	for i, row := range rows {
		flat[i] = toResponse(row, mediaRows[row.ID], owner.ID, hidden)
	}

	comments := utils.BuildTree(flat,
		func(c dto.CommentResponse) uuid.UUID { return c.ID },
		func(c dto.CommentResponse) *uuid.UUID { return c.ParentID },
		func(c *dto.CommentResponse, replies []dto.CommentResponse) { c.Replies = replies },
	)

	return &dto.CommentListResponse{
		Comments: comments,
		Total:    total,
		Limit:    page.Limit(),
		Offset:   page.Offset(),
	}, nil
}

func (s *service) load(ctx context.Context, ref spec.CommentRef) (*model.Comment, error) {
	comment, err := s.repo.GetCommentByID(ctx, ref)
	if err != nil {
		return nil, err
	}
	if comment == nil {
		return nil, ErrNotFound
	}

	return comment, nil
}

func (s *service) mediaTarget(ctx context.Context, ref spec.CommentRef, mediaDir string) upload.MediaTarget {
	return upload.MediaTarget{
		SubDir: mediaDir,
		Record: func(r upload.MediaRecord) (int64, error) {
			return s.repo.AddCommentMedia(ctx, spec.NewCommentMedia{Kind: ref.Kind, NewMedia: r.NewMedia(ref.CommentID)})
		},
	}
}

func (s *service) notifyCreated(ctx context.Context, reference notification.Reference, actorID uuid.UUID, ownerID uuid.UUID, parent *model.Comment, body string) {
	base, ok := s.notice(ctx, reference, actorID)
	if !ok {
		return
	}
	base.EmailQuote = richtext.Paragraphs(body)

	kind := spec.CommentKind(reference.Kind)
	family := familyOf(kind)
	notified := map[uuid.UUID]struct{}{actorID: {}}

	if parent != nil {
		if _, done := notified[parent.Author.ID]; !done {
			notified[parent.Author.ID] = struct{}{}
			s.send(ctx, base, parent.Author.ID, dto.NotificationType(family+"_comment_reply"), replyAction)
		}
	}

	if _, done := notified[ownerID]; ownerID != uuid.Nil && !done {
		s.send(ctx, base, ownerID, dto.NotificationType(family+"_commented"), commentedAction+nounOf(family))
	}
}

func (s *service) notifyLiked(ctx context.Context, ref spec.CommentRef, comment *model.Comment, actorID uuid.UUID) {
	reference, err := referenceTo(ref, comment)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("comment_id", ref.CommentID.String()).Msg("locate liked comment failed")
		return
	}

	owner, err := s.repo.GetTargetOwner(ctx, spec.CommentTarget{Kind: ref.Kind, ID: reference.EntityID})
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("comment_id", ref.CommentID.String()).Msg("like notice skipped, the commented page could not be loaded")
		return
	}
	reference.HideActor = owner.Anonymous && owner.ID == actorID

	base, ok := s.notice(ctx, reference, actorID)
	if !ok {
		return
	}

	s.send(ctx, base, comment.Author.ID, dto.NotifCommentLiked, likeAction)
}

func (s *service) notifyEdited(ctx context.Context, ref spec.CommentRef, comment *model.Comment, editorID uuid.UUID) {
	reference, err := referenceTo(ref, comment)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("comment_id", ref.CommentID.String()).Msg("locate edited comment failed")
		return
	}

	target, err := reference.Resolve()
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("comment_id", ref.CommentID.String()).Msg("resolve edited comment failed")
		return
	}

	editor, err := s.userRepo.GetByID(ctx, editorID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("editor_id", editorID.String()).Msg("edit notice skipped, editor lookup failed")
		return
	}
	if editor == nil {
		return
	}

	err = s.notifSvc.Notify(ctx, dto.NotifyParams{
		RecipientID:   comment.Author.ID,
		Type:          dto.NotifContentEdited,
		ReferenceID:   reference.EntityID,
		ReferenceType: target.ReferenceType(reference),
		ActorID:       editorID,
		Message:       editedMessage,
		EmailActor:    editor.DisplayName,
		EmailAction:   editedAction,
		EmailLink:     target.LinkURL(reference),
	})
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("recipient_id", comment.Author.ID.String()).Msg("edit notice not sent")
	}
}

func (s *service) notice(ctx context.Context, reference notification.Reference, actorID uuid.UUID) (dto.NotifyParams, bool) {
	target, err := reference.Resolve()
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("kind", string(reference.Kind)).Msg("resolve comment reference failed")
		return dto.NotifyParams{}, false
	}

	actor, err := s.userRepo.GetByID(ctx, actorID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("actor_id", actorID.String()).Msg("load comment actor failed")
		return dto.NotifyParams{}, false
	}
	if actor == nil {
		return dto.NotifyParams{}, false
	}

	return dto.NotifyParams{
		ReferenceID:   reference.EntityID,
		ReferenceType: target.ReferenceType(reference),
		ActorID:       actorID,
		HideActor:     reference.HideActor,
		EmailActor:    actor.DisplayLabel(),
		EmailLink:     target.LinkURL(reference),
	}, true
}

func (s *service) send(ctx context.Context, base dto.NotifyParams, recipientID uuid.UUID, notifType dto.NotificationType, action string) {
	params := base
	params.RecipientID = recipientID
	params.Type = notifType
	params.EmailAction = action

	if err := s.notifSvc.Notify(ctx, params); err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("type", string(notifType)).Str("recipient_id", recipientID.String()).Msg("comment notification failed")
	}
}

func toReference(target spec.CommentTarget, commentID uuid.UUID) notification.Reference {
	return notification.Reference{
		Kind:     notification.Kind(target.Kind),
		EntityID: target.ID,
		ChildID:  commentID,
	}
}

func referenceTo(ref spec.CommentRef, comment *model.Comment) (notification.Reference, error) {
	entityID, err := uuid.Parse(comment.EntityID)
	if err != nil {
		return notification.Reference{}, fmt.Errorf("entity id of comment %s: %w", comment.ID, err)
	}

	return toReference(spec.CommentTarget{Kind: ref.Kind, ID: entityID}, comment.ID), nil
}

func (s *service) Likers(ctx context.Context, target spec.CommentTarget, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	ref := spec.CommentRef{Kind: target.Kind, CommentID: commentID}

	comment, err := s.load(ctx, ref)
	if err != nil {
		return nil, err
	}
	if comment.EntityID != target.ID.String() {
		return nil, ErrNotFound
	}

	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, viewerID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	owner, err := s.repo.GetTargetOwner(ctx, target)
	if err != nil {
		return nil, err
	}

	if s.writerHidden(ctx, owner, viewerID) {
		blockedIDs = append(slices.Clip(blockedIDs), owner.ID)
	}

	likers, total, err := s.repo.ListCommentLikers(ctx, spec.CommentLikerPage{
		Kind:           ref.Kind,
		CommentID:      ref.CommentID,
		ExcludeUserIDs: blockedIDs,
		Limit:          page.Limit(),
		Offset:         page.Offset(),
	})
	if err != nil {
		return nil, err
	}

	users := make([]dto.UserResponse, 0, len(likers))
	for _, liker := range likers {
		users = append(users, dto.UserResponse{
			ID:          liker.ID,
			Username:    liker.Username,
			DisplayName: liker.DisplayName,
			AvatarURL:   liker.AvatarURL,
			Role:        role.Role(liker.Role),
		})
	}

	return &dto.CommentLikerListResponse{Likers: users, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) writerHidden(ctx context.Context, owner model.CommentOwner, viewerID uuid.UUID) bool {
	if !owner.Anonymous || owner.ID == viewerID {
		return false
	}

	return viewerID == uuid.Nil || !s.authz.Can(ctx, viewerID, authz.PermEditAnyFanfic)
}

func toResponse(row model.Comment, mediaRows []model.Media, ownerID uuid.UUID, writerHidden bool) dto.CommentResponse {
	isAuthor := ownerID != uuid.Nil && row.Author.ID == ownerID

	var author *dto.UserResponse
	if !isAuthor || !writerHidden {
		author = &dto.UserResponse{
			ID:          row.Author.ID,
			Username:    row.Author.Username,
			DisplayName: row.Author.DisplayName,
			AvatarURL:   row.Author.AvatarURL,
			Role:        role.Role(row.Author.Role),
			Banned:      row.AuthorBanned,
		}
	}

	return dto.CommentResponse{
		ID:        row.ID,
		ParentID:  row.ParentID,
		Author:    author,
		Body:      row.Body,
		Media:     model.MediaToResponse(mediaRows),
		LikeCount: row.LikeCount,
		UserLiked: row.UserLiked,
		IsAuthor:  isAuthor,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func auditEntry(ref spec.CommentRef, action string, actorID uuid.UUID, authorID uuid.UUID) audit.NewEntry {
	family := familyOf(ref.Kind)

	return audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.Action(family + "_comment_" + action),
		TargetType: audit.TargetType(family + "_comment"),
		TargetID:   ref.CommentID.String(),
		SubjectID:  authorID,
	}
}

func familyOf(kind spec.CommentKind) string {
	family, _, _ := strings.Cut(string(kind), "_")

	return family
}

func nounOf(family string) string {
	if noun, ok := familyNouns[family]; ok {
		return noun
	}

	return family
}
