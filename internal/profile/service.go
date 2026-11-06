package profile

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/session"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/text"
	"fanfiction.moe/internal/upload"
	userpkg "fanfiction.moe/internal/user"

	"github.com/google/uuid"
)

type (
	Service interface {
		GetProfile(ctx context.Context, username string, viewerID uuid.UUID) (*dto.UserProfileResponse, error)
		UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) error
		UploadAvatar(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		UploadBanner(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		ChangePassword(ctx context.Context, userID uuid.UUID, currentToken string, req dto.ChangePasswordRequest) error
		DeleteAccount(ctx context.Context, userID uuid.UUID, req dto.DeleteAccountRequest) error
	}

	service struct {
		userRepo       repository.UserRepository
		auditRepo      repository.AuditLogRepository
		userSvc        userpkg.Service
		uploadSvc      upload.Service
		settingsSvc    settings.Service
		contentFilter  *contentfilter.Manager
		identityFilter *contentfilter.Manager
		session        *session.Manager
	}
)

const (
	maxPronounLength  = 10
	maxGenderLength   = 30
	defaultProfileTab = "stories"
	avatarDir         = "avatars"
	bannerDir         = "banners"
)

var (
	validProfileTabs = map[string]bool{
		"stories":   true,
		"series":    true,
		"bookmarks": true,
		"universes": true,
	}

	validDMsFrom = map[string]bool{
		"nobody":    true,
		"following": true,
		"everyone":  true,
	}
)

func NewService(
	userRepo repository.UserRepository,
	auditRepo repository.AuditLogRepository,
	userSvc userpkg.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
	contentFilter *contentfilter.Manager,
	identityFilter *contentfilter.Manager,
	sessionMgr *session.Manager,
) Service {
	return &service{
		userRepo:       userRepo,
		auditRepo:      auditRepo,
		userSvc:        userSvc,
		uploadSvc:      uploadSvc,
		settingsSvc:    settingsSvc,
		contentFilter:  contentFilter,
		identityFilter: identityFilter,
		session:        sessionMgr,
	}
}

func (s *service) audit(ctx context.Context, entry audit.NewEntry) {
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
}

func (s *service) GetProfile(ctx context.Context, username string, viewerID uuid.UUID) (*dto.UserProfileResponse, error) {
	user, stats, err := s.userRepo.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: username, ViewerID: viewerID})
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return user.ToProfileResponse(stats, user.ID == viewerID), nil
}

func (s *service) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) error {
	req.DisplayName = userpkg.ClampDisplayName(req.DisplayName)
	if req.DisplayName == "" {
		return ErrEmptyDisplayName
	}
	if err := s.identityFilter.Check(ctx, req.DisplayName); err != nil {
		return err
	}

	req.Website = strings.TrimSpace(req.Website)
	if err := validateWebsite(req.Website); err != nil {
		return err
	}
	if err := s.contentFilter.Check(ctx, req.Bio, req.Website, req.Gender, req.PronounSubject, req.PronounPossessive); err != nil {
		return err
	}
	if req.DefaultProfileTab == "" {
		req.DefaultProfileTab = defaultProfileTab
	}
	if !validProfileTabs[req.DefaultProfileTab] {
		return ErrInvalidDefaultProfileTab
	}
	req.Gender = text.ClampRunes(strings.TrimSpace(req.Gender), maxGenderLength)
	req.PronounSubject = text.ClampRunes(strings.TrimSpace(req.PronounSubject), maxPronounLength)
	req.PronounPossessive = text.ClampRunes(strings.TrimSpace(req.PronounPossessive), maxPronounLength)
	req.BannerPosition = min(max(req.BannerPosition, 0), 100)

	current, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if current == nil {
		return ErrUserNotFound
	}

	if current.DisplayNameLocked && req.DisplayName != current.DisplayName {
		return ErrDisplayNameLocked
	}
	if req.DMsFrom == "" {
		req.DMsFrom = current.DMsFrom
	}
	if !validDMsFrom[req.DMsFrom] {
		return ErrInvalidDMsFrom
	}

	return s.userRepo.UpdateProfile(ctx, spec.UserProfileUpdate{UserID: userID, Profile: req})
}

func validateWebsite(website string) error {
	if website == "" {
		return nil
	}

	parsed, err := url.Parse(website)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ErrInvalidWebsite
	}

	return nil
}

func (s *service) UploadAvatar(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	avatarURL, err := s.uploadSvc.SaveImage(ctx, avatarDir, userID, fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.userRepo.UpdateAvatarURL(ctx, spec.UserAvatarUpdate{UserID: userID, AvatarURL: avatarURL}); err != nil {
		return "", fmt.Errorf("update avatar url: %w", err)
	}

	return avatarURL, nil
}

func (s *service) UploadBanner(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	bannerURL, err := s.uploadSvc.SaveImage(ctx, bannerDir, userID, fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.userRepo.UpdateBannerURL(ctx, spec.UserBannerUpdate{UserID: userID, BannerURL: bannerURL}); err != nil {
		return "", fmt.Errorf("update banner url: %w", err)
	}

	return bannerURL, nil
}

func (s *service) ChangePassword(ctx context.Context, userID uuid.UUID, currentToken string, req dto.ChangePasswordRequest) error {
	if err := s.userSvc.CheckPassword(ctx, userID, req.OldPassword); err != nil {
		return err
	}

	passwordHash, err := s.userSvc.HashPassword(ctx, req.NewPassword)
	if err != nil {
		return err
	}

	if err := s.userRepo.SetPasswordHash(ctx, spec.UserPasswordHashUpdate{UserID: userID, PasswordHash: passwordHash}); err != nil {
		return fmt.Errorf("set password: %w", err)
	}

	othersRevoked := true
	if err := s.session.DeleteAllForUserExcept(ctx, spec.SessionDeletionExcept{UserID: userID, KeepToken: currentToken}); err != nil {
		othersRevoked = false
		logger.Ctx(ctx).Error().Err(err).Str("user_id", userID.String()).Msg("failed to invalidate other sessions after password change")
	}

	s.audit(ctx, audit.NewEntry{
		ActorID:    userID,
		Action:     audit.ActionChangePassword,
		TargetType: audit.TargetUser,
		TargetID:   userID.String(),
		Details:    fmt.Sprintf("other_sessions_revoked=%t", othersRevoked),
		SubjectID:  userID,
	})

	return nil
}

func (s *service) DeleteAccount(ctx context.Context, userID uuid.UUID, req dto.DeleteAccountRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user for cleanup: %w", err)
	}
	if user == nil {
		return ErrUserNotFound
	}

	if err := s.userSvc.CheckPassword(ctx, userID, req.Password); err != nil {
		return err
	}

	s.audit(ctx, audit.NewEntry{
		ActorID:    userID,
		Action:     audit.ActionDeleteAccount,
		TargetType: audit.TargetUser,
		TargetID:   userID.String(),
	})

	if err := s.userRepo.DeleteAccount(ctx, userID); err != nil {
		return err
	}

	s.session.Disconnect(userID)
	s.uploadSvc.Delete(user.AvatarURL, user.BannerURL)

	return nil
}
