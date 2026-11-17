package admin

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/giphy/banlist"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
)

const userSearchLimit = 1000

type (
	Service interface {
		ListUsers(ctx context.Context, search string, page bounds.Page) (*dto.AdminUserListResponse, error)
		GetUser(ctx context.Context, targetID uuid.UUID) (*dto.AdminUserDetailResponse, error)
		SetUserRole(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, r role.Role) error
		RemoveUserRole(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, r role.Role) error
		BanUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, reason string) error
		UnbanUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error
		LockUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, reason string) error
		UnlockUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error
		DeleteUser(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error
		ResetUserPassword(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) (string, error)
		SetUserEmail(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, email string) error
		VerifyUserEmail(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error
		UnverifyUserEmail(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error
		SetUserDisplayName(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, displayName string) error
		SetDisplayNameLocked(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID, locked bool) error
		ForceLogout(ctx context.Context, actorID uuid.UUID, targetID uuid.UUID) error
		GetUserAuditLog(ctx context.Context, targetID uuid.UUID, page bounds.Page) (*dto.AuditLogListResponse, error)

		GetSettings(ctx context.Context) (*dto.SettingsResponse, error)
		UpdateSettings(ctx context.Context, actorID uuid.UUID, settings map[string]string) error
		SendTestEmail(ctx context.Context, actorID uuid.UUID) error

		GetAuditLog(ctx context.Context, action audit.Action, page bounds.Page) (*dto.AuditLogListResponse, error)

		CreateInvite(ctx context.Context, actorID uuid.UUID) (*dto.InviteResponse, error)
		ListInvites(ctx context.Context, page bounds.Page) (*dto.InviteListResponse, error)
		DeleteInvite(ctx context.Context, actorID uuid.UUID, code string) error

		GetPermissionSettings(ctx context.Context) (*dto.PermissionSettingsResponse, error)
		UpdateRolePermissions(ctx context.Context, actorID uuid.UUID, roleName string, perms []string) error

		ListBannedGiphy(ctx context.Context) (*dto.BannedGiphyListResponse, error)
		AddBannedGiphy(ctx context.Context, actorID uuid.UUID, req dto.AddBannedGiphyRequest) (*dto.AddBannedGiphyResponse, error)
		RemoveBannedGiphy(ctx context.Context, actorID uuid.UUID, kind, value string) error
	}

	service struct {
		userRepo       repository.UserRepository
		searchRepo     repository.SearchRepository
		roleRepo       repository.RoleRepository
		auditRepo      repository.AuditLogRepository
		inviteRepo     repository.InviteRepository
		permissionRepo repository.PermissionRepository
		sessionMgr     *session.Manager
		settingsSvc    settings.Service
		emailSvc       email.Service
		authSvc        auth.Service
		giphyBanlist   banlist.Service
	}
)

func NewService(
	userRepo repository.UserRepository,
	searchRepo repository.SearchRepository,
	roleRepo repository.RoleRepository,
	auditRepo repository.AuditLogRepository,
	inviteRepo repository.InviteRepository,
	permissionRepo repository.PermissionRepository,
	sessionMgr *session.Manager,
	settingsSvc settings.Service,
	emailSvc email.Service,
	authSvc auth.Service,
	giphyBanlist banlist.Service,
) Service {
	return &service{
		userRepo:       userRepo,
		searchRepo:     searchRepo,
		roleRepo:       roleRepo,
		auditRepo:      auditRepo,
		inviteRepo:     inviteRepo,
		permissionRepo: permissionRepo,
		sessionMgr:     sessionMgr,
		settingsSvc:    settingsSvc,
		emailSvc:       emailSvc,
		authSvc:        authSvc,
		giphyBanlist:   giphyBanlist,
	}
}

func (s *service) guardedAction(ctx context.Context, actorID, targetID uuid.UUID, fn func(target *model.User) error) error {
	actorRole, err := s.roleRepo.GetRole(ctx, actorID)
	if err != nil {
		return fmt.Errorf("get actor role: %w", err)
	}

	target, err := s.userRepo.GetByID(ctx, targetID)
	if err != nil {
		return fmt.Errorf("get target user: %w", err)
	}
	if target == nil {
		target = &model.User{ID: targetID}
	}

	targetRole := role.Role(target.Role)

	if targetRole == role.RoleSuperAdmin {
		return ErrProtectedUser
	}

	if targetRole.Rank() >= actorRole.Rank() {
		return ErrProtectedUser
	}

	return fn(target)
}

func (s *service) audit(ctx context.Context, actorID uuid.UUID, action audit.Action, targetType audit.TargetType, targetID string) {
	s.auditDetails(ctx, actorID, action, targetType, targetID, "")
}

func (s *service) auditDetails(ctx context.Context, actorID uuid.UUID, action audit.Action, targetType audit.TargetType, targetID, details string) {
	if err := s.auditRepo.Create(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Details:    details,
	}); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(action)).Msg("failed to write audit log")
	}
}

func (s *service) auditUser(ctx context.Context, actorID uuid.UUID, action audit.Action, subjectID uuid.UUID) {
	s.auditUserDetails(ctx, actorID, action, subjectID, "")
}

func (s *service) auditUserDetails(ctx context.Context, actorID uuid.UUID, action audit.Action, subjectID uuid.UUID, details string) {
	if err := s.auditRepo.Create(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     action,
		TargetType: audit.TargetUser,
		TargetID:   subjectID.String(),
		Details:    details,
		SubjectID:  subjectID,
	}); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(action)).Msg("failed to write audit log")
	}
}
