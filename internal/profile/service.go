package profile

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/social"
	"fanfiction.moe/internal/text"
	"fanfiction.moe/internal/upload"
	userpkg "fanfiction.moe/internal/user"

	"github.com/google/uuid"
)

type (
	Service interface {
		GetProfile(ctx context.Context, username string, reader spec.Reader) (*dto.UserProfileResponse, error)
		UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) error
		UploadAvatar(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		UploadBanner(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		DeleteAccount(ctx context.Context, userID uuid.UUID, req dto.DeleteAccountRequest) error
	}

	service struct {
		userRepo       repository.UserRepository
		fanficRepo     repository.FanficRepository
		auditRepo      repository.AuditLogRepository
		userSvc        userpkg.Service
		uploadSvc      upload.Service
		settingsSvc    settings.Service
		contentFilter  *contentfilter.Manager
		identityFilter *contentfilter.Manager
		blockSvc       block.Service
	}
)

const (
	maxPronounLength  = 10
	maxGenderLength   = 30
	defaultProfileTab = "stories"
	dobLayout         = "2006-01-02"
	adultAge          = 18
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
		dto.DMsFromNobody:    true,
		dto.DMsFromFollowing: true,
		dto.DMsFromEveryone:  true,
	}
)

func NewService(
	userRepo repository.UserRepository,
	fanficRepo repository.FanficRepository,
	auditRepo repository.AuditLogRepository,
	userSvc userpkg.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
	contentFilter *contentfilter.Manager,
	identityFilter *contentfilter.Manager,
	blockSvc block.Service,
) Service {
	return &service{
		userRepo:       userRepo,
		fanficRepo:     fanficRepo,
		auditRepo:      auditRepo,
		userSvc:        userSvc,
		uploadSvc:      uploadSvc,
		settingsSvc:    settingsSvc,
		contentFilter:  contentFilter,
		identityFilter: identityFilter,
		blockSvc:       blockSvc,
	}
}

func (s *service) GetProfile(ctx context.Context, username string, reader spec.Reader) (*dto.UserProfileResponse, error) {
	blocked, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	found, err := s.userRepo.GetProfileByUsername(ctx, spec.UserProfileLookup{Username: username, Reader: reader, ExcludeUserIDs: blocked})
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}
	if found == nil {
		return nil, ErrUserNotFound
	}

	return found.ToProfileResponse(found.ID == reader.ID), nil
}

func (s *service) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) error {
	if err := validateDOB(req.DOB); err != nil {
		return err
	}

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
	fediverse := ""
	if req.SocialFediverse != nil {
		fediverse = *req.SocialFediverse
	}
	bio, ok := richtext.Simple.Clean(req.Bio, richtext.MaxBytes)
	if !ok {
		return ErrBioTooLong
	}
	req.Bio = bio
	if err := s.contentFilter.Check(ctx, req.Bio, richtext.PlainText(req.Bio), req.Website, fediverse, req.Gender, req.PronounSubject, req.PronounPossessive); err != nil {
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

	languages, err := s.knownLanguages(ctx, req.DefaultLanguage, req.StoryLanguages)
	if err != nil {
		return err
	}
	req.StoryLanguages = languages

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
	if req.SocialFediverse == nil {
		fediverse = current.SocialFediverse
	}
	req.SocialFediverse = &fediverse

	accounts := []struct {
		platform social.Platform
		sent     *string
		saved    string
	}{
		{social.X, &req.SocialTwitter, current.SocialTwitter},
		{social.Bluesky, &req.SocialBluesky, current.SocialBluesky},
		{social.Tumblr, &req.SocialTumblr, current.SocialTumblr},
		{social.GitHub, &req.SocialGithub, current.SocialGithub},
		{social.Discord, &req.SocialDiscord, current.SocialDiscord},
		{social.Fediverse, req.SocialFediverse, current.SocialFediverse},
	}
	for _, account := range accounts {
		normalised, err := social.Normalise(account.platform, *account.sent)
		if err != nil && strings.TrimSpace(*account.sent) != strings.TrimSpace(account.saved) {
			return err
		}
		if err == nil {
			*account.sent = normalised
		}
	}

	if req.DMsFrom == "" {
		req.DMsFrom = current.DMsFrom
	}
	if !validDMsFrom[req.DMsFrom] {
		return ErrInvalidDMsFrom
	}
	if req.DOB != current.DOB && isUnderAdultAge(req.DOB) {
		req.HideMature = true
	}

	return s.userRepo.UpdateProfile(ctx, spec.UserProfileUpdate{UserID: userID, Profile: req})
}

func (s *service) knownLanguages(ctx context.Context, defaultLanguage string, chosen []string) ([]string, error) {
	languages, err := s.fanficRepo.GetLanguages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list languages: %w", err)
	}

	known := make(map[string]bool, len(languages))
	for _, language := range languages {
		known[language.Code] = true
	}

	if defaultLanguage != "" && !known[defaultLanguage] {
		return nil, ErrUnknownLanguage
	}

	kept := make([]string, 0, len(chosen))
	for _, code := range chosen {
		if !known[code] {
			return nil, ErrUnknownLanguage
		}
		if !slices.Contains(kept, code) {
			kept = append(kept, code)
		}
	}

	return kept, nil
}

func validateDOB(dob string) error {
	if dob == "" {
		return nil
	}

	parsed, err := time.Parse(dobLayout, dob)
	if err != nil {
		return ErrInvalidDOB
	}

	if parsed.After(time.Now().UTC()) {
		return ErrFutureDOB
	}

	return nil
}

func isUnderAdultAge(dob string) bool {
	parsed, err := time.Parse(dobLayout, dob)
	if err != nil {
		return false
	}

	return time.Now().UTC().Before(parsed.AddDate(adultAge, 0, 0))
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

func (s *service) DeleteAccount(ctx context.Context, userID uuid.UUID, req dto.DeleteAccountRequest) error {
	user, err := s.userSvc.CheckPassword(ctx, userID, req.Password)
	if err != nil {
		return err
	}

	err = s.userRepo.RemoveAccount(ctx, spec.AccountDeletion{
		UserID: userID,
		Audit: audit.NewEntry{
			ActorID:    userID,
			Action:     audit.ActionDeleteAccount,
			TargetType: audit.TargetUser,
			TargetID:   userID.String(),
		},
	})
	if err != nil {
		return err
	}

	s.uploadSvc.Delete(user.AvatarURL, user.BannerURL)

	return nil
}
