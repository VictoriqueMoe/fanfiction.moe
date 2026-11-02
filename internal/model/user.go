package model

import (
	"strings"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	User struct {
		ID                 uuid.UUID
		Username           string
		PasswordHash       string
		DisplayName        string
		DisplayNameLocked  bool
		CreatedAt          string
		Bio                string
		AvatarURL          string
		BannerURL          string
		PronounSubject     string
		PronounPossessive  string
		BannedAt           *string
		BannedBy           *uuid.UUID
		BanReason          string
		LockedAt           *string
		LockedBy           *uuid.UUID
		LockReason         string
		SocialTwitter      string
		SocialDiscord      string
		SocialTumblr       string
		SocialGithub       string
		SocialBluesky      string
		Website            string
		BannerPosition     float64
		Email              string
		EmailPublic        bool
		EmailVerified      bool
		VerifyGraceUntil   string
		EmailNotifications bool
		DefaultProfileTab  string
		Theme              string
		Role               string
	}
)

func (u *User) DisplayLabel() string {
	if u == nil {
		return "A user"
	}
	if name := strings.TrimSpace(u.DisplayName); name != "" {
		return name
	}
	if name := strings.TrimSpace(u.Username); name != "" {
		return name
	}
	return "A user"
}

func (u *User) ToPrivateFields() *dto.UserPrivateFields {
	return &dto.UserPrivateFields{
		DisplayNameLocked:  u.DisplayNameLocked,
		EmailVerified:      u.EmailVerified,
		VerifyGraceUntil:   u.VerifyGraceUntil,
		EmailNotifications: u.EmailNotifications,
		DefaultProfileTab:  u.DefaultProfileTab,
		Theme:              u.Theme,
	}
}

func (u *User) ToResponse() *dto.UserResponse {
	return &dto.UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		AvatarURL:   u.AvatarURL,
		Role:        role.Role(u.Role),
		CreatedAt:   u.CreatedAt,
		Banned:      u.BannedAt != nil,
		BanReason:   u.BanReason,
		Locked:      u.LockedAt != nil,
		LockReason:  u.LockReason,
	}
}
