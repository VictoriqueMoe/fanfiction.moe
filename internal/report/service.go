package report

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/text"

	"github.com/google/uuid"
)

type (
	Service interface {
		Create(ctx context.Context, reporterID uuid.UUID, req dto.CreateReportRequest) (bool, error)
		List(ctx context.Context, status string, page bounds.Page) (*dto.ReportListResponse, error)
		Resolve(ctx context.Context, id int64, resolvedBy uuid.UUID, comment string) error
	}

	service struct {
		reportRepo    repository.ReportRepository
		roleRepo      repository.RoleRepository
		userRepo      repository.UserRepository
		auditRepo     repository.AuditLogRepository
		fanficRepo    repository.FanficRepository
		commentRepo   repository.CommentRepository
		bookmarkRepo  repository.BookmarkRepository
		categoryRepo  repository.CategoryRepository
		characterRepo repository.CharacterRepository
		universeRepo  repository.UniverseRepository
		chatRepo      repository.ChatRepository
		notifSvc      notification.Service
		authzSvc      authz.Service
	}

	target struct {
		contextID string
		subjectID *uuid.UUID
		excerpt   string
	}
)

const (
	TargetFanfic           = "fanfic"
	TargetChapter          = "chapter"
	TargetBookmark         = "bookmark"
	TargetUniverse         = "universe"
	TargetLorePage         = "lore_page"
	TargetCharacter        = "character"
	TargetUser             = "user"
	TargetChatMessage      = "chat_message"
	maxReasonRunes         = 2000
	maxExcerptRunes        = 500
	draftStatus            = "draft"
	universeKind           = "universe"
	adminReportsLink       = "/admin/reports"
	notificationsLink      = "/notifications"
	referenceReport        = "report"
	referenceReportOutcome = "report_resolved"
)

var (
	staffRoles = []role.Role{role.RoleSuperAdmin, role.RoleAdmin, role.RoleModerator, role.RoleWrangler}

	targetLabels = map[string]string{
		TargetFanfic:                      "story",
		TargetChapter:                     "chapter",
		string(spec.CommentKindFanfic):    "comment on a story",
		string(spec.CommentKindChapter):   "comment on a chapter",
		string(spec.CommentKindUniverse):  "comment on a universe",
		string(spec.CommentKindLorePage):  "comment on a lore page",
		string(spec.CommentKindCharacter): "comment on a character",
		TargetBookmark:                    "bookmark note",
		TargetUniverse:                    "universe",
		TargetLorePage:                    "lore page",
		TargetCharacter:                   "character",
		TargetUser:                        "member",
		TargetChatMessage:                 "letter",
	}
)

func NewService(
	reportRepo repository.ReportRepository,
	roleRepo repository.RoleRepository,
	userRepo repository.UserRepository,
	auditRepo repository.AuditLogRepository,
	fanficRepo repository.FanficRepository,
	commentRepo repository.CommentRepository,
	bookmarkRepo repository.BookmarkRepository,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
	universeRepo repository.UniverseRepository,
	chatRepo repository.ChatRepository,
	notifSvc notification.Service,
	authzSvc authz.Service,
) Service {
	return &service{
		reportRepo:    reportRepo,
		roleRepo:      roleRepo,
		userRepo:      userRepo,
		auditRepo:     auditRepo,
		fanficRepo:    fanficRepo,
		commentRepo:   commentRepo,
		bookmarkRepo:  bookmarkRepo,
		categoryRepo:  categoryRepo,
		characterRepo: characterRepo,
		universeRepo:  universeRepo,
		chatRepo:      chatRepo,
		notifSvc:      notifSvc,
		authzSvc:      authzSvc,
	}
}

func (s *service) Create(ctx context.Context, reporterID uuid.UUID, req dto.CreateReportRequest) (bool, error) {
	reason := strings.TrimSpace(req.Reason)
	if req.TargetType == "" || req.TargetID == "" || reason == "" {
		return false, ErrMissingFields
	}
	if utf8.RuneCountInString(reason) > maxReasonRunes {
		return false, ErrReasonTooLong
	}

	targetID, err := uuid.Parse(req.TargetID)
	if err != nil {
		return false, ErrTargetNotFound
	}

	found, err := s.describe(ctx, reporterID, req.TargetType, targetID, req.ContextID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return false, ErrTargetNotFound
	}
	if err != nil {
		return false, err
	}
	if found.subjectID != nil && *found.subjectID == reporterID {
		return false, ErrOwnContent
	}

	created, err := s.reportRepo.Create(ctx, spec.NewReport{
		ReporterID: reporterID,
		TargetType: req.TargetType,
		TargetID:   targetID.String(),
		ContextID:  found.contextID,
		SubjectID:  found.subjectID,
		Excerpt:    text.ClampRunes(strings.TrimSpace(found.excerpt), maxExcerptRunes),
		Reason:     reason,
	})
	if err != nil {
		return false, err
	}

	if created {
		go s.tellModerators(context.WithoutCancel(ctx), reporterID, req.TargetType, reason)
	}

	return created, nil
}

func (s *service) describe(ctx context.Context, reporterID uuid.UUID, targetType string, id uuid.UUID, contextID string) (target, error) {
	switch targetType {
	case TargetFanfic:
		return s.describeFanfic(ctx, reporterID, id)
	case TargetChapter:
		return s.describeChapter(ctx, reporterID, id)
	case string(spec.CommentKindFanfic), string(spec.CommentKindChapter), string(spec.CommentKindUniverse),
		string(spec.CommentKindLorePage), string(spec.CommentKindCharacter):
		return s.describeComment(ctx, spec.CommentRef{Kind: spec.CommentKind(targetType), CommentID: id})
	case TargetBookmark:
		return s.describeBookmark(ctx, id, contextID)
	case TargetUniverse:
		return s.describeUniverse(ctx, id)
	case TargetLorePage:
		return s.describeLorePage(ctx, id)
	case TargetCharacter:
		return s.describeCharacter(ctx, id)
	case TargetUser:
		return s.describeUser(ctx, id)
	case TargetChatMessage:
		return s.describeChatMessage(ctx, reporterID, id)
	}

	return target{}, ErrUnknownTarget
}

func (s *service) describeFanfic(ctx context.Context, reporterID, id uuid.UUID) (target, error) {
	story, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return target{}, err
	}
	if story == nil || (story.Status == draftStatus && story.Author.ID != reporterID) {
		return target{}, ErrTargetNotFound
	}

	return target{subjectID: &story.Author.ID, excerpt: story.Title}, nil
}

func (s *service) describeChapter(ctx context.Context, reporterID, id uuid.UUID) (target, error) {
	place, err := s.fanficRepo.GetChapterPlace(ctx, id)
	if err != nil {
		return target{}, err
	}
	if place == nil {
		return target{}, ErrTargetNotFound
	}

	story, err := s.describeFanfic(ctx, reporterID, place.FanficID)
	if err != nil {
		return target{}, err
	}
	story.contextID = place.FanficID.String()
	story.excerpt = fmt.Sprintf("%s, chapter %d", story.excerpt, place.ChapterNum)

	return story, nil
}

func (s *service) describeComment(ctx context.Context, ref spec.CommentRef) (target, error) {
	comment, err := s.commentRepo.GetCommentByID(ctx, ref)
	if err != nil {
		return target{}, err
	}
	if comment == nil {
		return target{}, ErrTargetNotFound
	}

	on, err := s.commentRepo.GetCommentTarget(ctx, ref)
	if err != nil {
		return target{}, err
	}

	return target{contextID: on.ID.String(), subjectID: &comment.Author.ID, excerpt: comment.Body}, nil
}

func (s *service) describeBookmark(ctx context.Context, fanficID uuid.UUID, ownerID string) (target, error) {
	owner, err := uuid.Parse(ownerID)
	if err != nil {
		return target{}, ErrTargetNotFound
	}

	bookmark, err := s.bookmarkRepo.Get(ctx, spec.FanficUserRef{UserID: owner, FanficID: fanficID})
	if err != nil {
		return target{}, err
	}
	if bookmark == nil || bookmark.IsPrivate || strings.TrimSpace(bookmark.Notes) == "" {
		return target{}, ErrTargetNotFound
	}

	return target{contextID: owner.String(), subjectID: &owner, excerpt: bookmark.Notes}, nil
}

func (s *service) describeUniverse(ctx context.Context, id uuid.UUID) (target, error) {
	universe, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return target{}, err
	}
	if universe == nil || universe.Kind != universeKind || universe.Universe == nil {
		return target{}, ErrTargetNotFound
	}

	excerpt := universe.Name
	if universe.Universe.Tagline != "" {
		excerpt += ": " + universe.Universe.Tagline
	}

	return target{subjectID: &universe.Universe.Owner.ID, excerpt: excerpt}, nil
}

func (s *service) describeLorePage(ctx context.Context, id uuid.UUID) (target, error) {
	page, err := s.universeRepo.GetLorePage(ctx, id)
	if err != nil {
		return target{}, err
	}
	if page == nil {
		return target{}, ErrTargetNotFound
	}

	return target{contextID: page.CategoryID.String(), subjectID: &page.OwnerID, excerpt: page.UniverseName + ": " + page.Title}, nil
}

func (s *service) describeCharacter(ctx context.Context, id uuid.UUID) (target, error) {
	character, err := s.characterRepo.GetByID(ctx, id)
	if err != nil {
		return target{}, err
	}
	if character == nil {
		return target{}, ErrTargetNotFound
	}

	described := target{excerpt: character.Name}
	if character.Owner != nil {
		described.subjectID = &character.Owner.ID
	}

	return described, nil
}

func (s *service) describeUser(ctx context.Context, id uuid.UUID) (target, error) {
	member, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return target{}, err
	}
	if member == nil {
		return target{}, ErrTargetNotFound
	}

	excerpt := member.DisplayLabel()
	if bio := strings.TrimSpace(member.Bio); bio != "" {
		excerpt += ": " + bio
	}

	return target{subjectID: &member.ID, excerpt: excerpt}, nil
}

func (s *service) describeChatMessage(ctx context.Context, reporterID, id uuid.UUID) (target, error) {
	message, err := s.chatRepo.GetMessageByID(ctx, id)
	if err != nil {
		return target{}, err
	}
	if message == nil {
		return target{}, ErrTargetNotFound
	}

	member, err := s.chatRepo.IsMember(ctx, spec.ChatMemberRef{RoomID: message.RoomID, UserID: reporterID})
	if err != nil {
		return target{}, err
	}
	if !member {
		return target{}, ErrTargetNotFound
	}

	return target{contextID: message.RoomID.String(), subjectID: &message.Sender.ID, excerpt: message.Body}, nil
}

func (s *service) tellModerators(ctx context.Context, reporterID uuid.UUID, targetType, reason string) {
	staff, err := s.roleRepo.GetUsersByRoles(ctx, staffRoles)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("report: could not find moderators to tell")
		return
	}

	moderators := slices.DeleteFunc(staff, func(id uuid.UUID) bool {
		return !s.authzSvc.Can(ctx, id, authz.PermManageReports)
	})

	reporterName := "A member"
	reporter, err := s.userRepo.GetByID(ctx, reporterID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("report: reporter name left out")
	}
	if reporter != nil {
		reporterName = reporter.DisplayLabel()
	}

	params := make([]dto.NotifyParams, 0, len(moderators))
	for _, moderatorID := range moderators {
		if moderatorID == reporterID {
			continue
		}
		params = append(params, dto.NotifyParams{
			RecipientID:   moderatorID,
			Type:          dto.NotifReport,
			ReferenceType: referenceReport,
			ActorID:       reporterID,
			Message:       reason,
			EmailActor:    reporterName,
			EmailAction:   "reported a " + targetLabels[targetType],
			EmailTitle:    reason,
			EmailLink:     adminReportsLink,
		})
	}

	s.notifSvc.NotifyMany(ctx, params)
}

func (s *service) List(ctx context.Context, status string, page bounds.Page) (*dto.ReportListResponse, error) {
	rows, total, err := s.reportRepo.List(ctx, spec.ReportFilter{Status: status, Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	reports := make([]dto.ReportResponse, 0, len(rows))
	for _, row := range rows {
		reports = append(reports, row.ToResponse())
	}

	return &dto.ReportListResponse{Reports: reports, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) Resolve(ctx context.Context, id int64, resolvedBy uuid.UUID, comment string) error {
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > maxReasonRunes {
		return ErrCommentTooLong
	}

	row, err := s.reportRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if row == nil {
		return ErrNotFound
	}

	resolved, err := s.reportRepo.Resolve(ctx, spec.ReportResolution{ID: id, ResolvedBy: resolvedBy, Comment: comment})
	if err != nil {
		return err
	}
	if !resolved {
		return ErrAlreadyResolved
	}

	if err := s.auditRepo.Create(ctx, audit.NewEntry{
		ActorID:    resolvedBy,
		Action:     audit.ActionReportResolve,
		TargetType: audit.TargetReport,
		TargetID:   strconv.FormatInt(id, 10),
		Details:    comment,
	}); err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("failed to write audit log")
	}

	message := "Your report on a " + targetLabels[row.TargetType] + " has been dealt with."
	if comment != "" {
		message += " " + comment
	}

	go func(ctx context.Context) {
		if err := s.notifSvc.Notify(ctx, dto.NotifyParams{
			RecipientID:   row.ReporterID,
			Type:          dto.NotifReportResolved,
			ReferenceType: referenceReportOutcome,
			Message:       message,
			EmailActor:    "A moderator",
			EmailAction:   "dealt with your report",
			EmailTitle:    comment,
			EmailLink:     notificationsLink,
		}); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Msg("report: reporter not told")
		}
	}(context.WithoutCancel(ctx))

	return nil
}
