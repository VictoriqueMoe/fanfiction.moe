package admin

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/auth"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/giphy/banlist"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
)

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

		ListBannedGifs(ctx context.Context) (*dto.BannedGiphyListResponse, error)
		AddBannedGif(ctx context.Context, actorID uuid.UUID, req dto.AddBannedGiphyRequest) (*dto.AddBannedGiphyResponse, error)
		RemoveBannedGif(ctx context.Context, actorID uuid.UUID, kind, value string) error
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

var (
	roleRank = map[role.Role]int{
		"":                   0,
		authz.RoleModerator:  1,
		authz.RoleWrangler:   1,
		authz.RoleAdmin:      2,
		authz.RoleSuperAdmin: 3,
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

func (s *service) guardedAction(ctx context.Context, actorID, targetID uuid.UUID, fn func() error) error {
	actorRole, err := s.roleRepo.GetRole(ctx, actorID)
	if err != nil {
		return fmt.Errorf("get actor role: %w", err)
	}

	targetRole, err := s.roleRepo.GetRole(ctx, targetID)
	if err != nil {
		return fmt.Errorf("get target role: %w", err)
	}

	if targetRole == authz.RoleSuperAdmin {
		return ErrProtectedUser
	}

	if roleRank[targetRole] >= roleRank[actorRole] {
		return ErrProtectedUser
	}

	return fn()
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

func (s *service) listUsers(ctx context.Context, search string, page bounds.Page) ([]model.User, int, error) {
	if search == "" {
		return s.userRepo.ListAll(ctx, spec.UserListFilter{Limit: page.Limit(), Offset: page.Offset()})
	}

	results, total, err := s.searchRepo.Search(ctx, spec.SearchQuery{
		SearchScope: spec.SearchScope{IncludeHidden: true},
		Query:       search,
		Types:       []model.SearchEntityType{model.SearchEntityUser},
		Limit:       page.Limit(),
		Offset:      page.Offset(),
	})
	if err != nil {
		return nil, 0, err
	}

	ids := make([]uuid.UUID, 0, len(results))
	for _, result := range results {
		id, err := uuid.Parse(result.ID)
		if err != nil {
			return nil, 0, fmt.Errorf("search result id: %w", err)
		}
		ids = append(ids, id)
	}

	found, err := s.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	byID := make(map[uuid.UUID]model.User, len(found))
	for _, user := range found {
		byID[user.ID] = user
	}

	users := make([]model.User, 0, len(ids))
	for _, id := range ids {
		if user, ok := byID[id]; ok {
			users = append(users, user)
		}
	}

	return users, total, nil
}

func (s *service) ListUsers(ctx context.Context, search string, page bounds.Page) (*dto.AdminUserListResponse, error) {
	users, total, err := s.listUsers(ctx, strings.TrimSpace(search), page)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	items := make([]dto.AdminUserItem, len(users))
	for i, u := range users {
		items[i] = dto.AdminUserItem{
			ID:          u.ID,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			AvatarURL:   u.AvatarURL,
			Role:        role.Role(u.Role),
			Banned:      u.BannedAt != nil,
			Locked:      u.LockedAt != nil,
			CreatedAt:   u.CreatedAt,
		}
	}

	return &dto.AdminUserListResponse{
		Users:  items,
		Total:  total,
		Limit:  page.Limit(),
		Offset: page.Offset(),
	}, nil
}

func (s *service) GetUser(ctx context.Context, targetID uuid.UUID) (*dto.AdminUserDetailResponse, error) {
	u, err := s.userRepo.GetByID(ctx, targetID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	resp := &dto.AdminUserDetailResponse{
		AdminUserItem: dto.AdminUserItem{
			ID:          u.ID,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			AvatarURL:   u.AvatarURL,
			Role:        role.Role(u.Role),
			Banned:      u.BannedAt != nil,
			Locked:      u.LockedAt != nil,
			CreatedAt:   u.CreatedAt,
		},
		Email:             u.Email,
		EmailVerified:     u.EmailVerified,
		DisplayNameLocked: u.DisplayNameLocked,
		BanReason:         u.BanReason,
		LockReason:        u.LockReason,
	}

	if u.BannedAt != nil {
		resp.BannedAt = *u.BannedAt
	}
	if u.BannedBy != nil {
		banner, err := s.userRepo.GetByID(ctx, *u.BannedBy)
		if err != nil {
			return nil, fmt.Errorf("get banned_by user: %w", err)
		}
		if banner != nil {
			resp.BannedBy = banner.ToResponse()
		}
	}
	if u.LockedAt != nil {
		resp.LockedAt = *u.LockedAt
	}

	return resp, nil
}

func generatePassword() (string, error) {
	const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	const length = 16

	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	out := make([]byte, length)
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}
