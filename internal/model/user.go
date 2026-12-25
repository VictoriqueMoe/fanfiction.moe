package model

import (
	"strings"
	"time"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

const (
	neutralPossessive = "their"
)

type (
	UserSummary struct {
		ID          uuid.UUID
		Username    string
		DisplayName string
		AvatarURL   string
		Role        string
	}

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
		Gender             string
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
		SocialFediverse    string
		Website            string
		BannerPosition     float64
		Email              string
		EmailPublic        bool
		EmailVerified      bool
		VerifyGraceUntil   string
		EmailNotifications bool
		DefaultProfileTab  string
		Theme              string
		DMsFrom            string
		HideMature         bool
		DOB                string
		DOBPublic          bool
		AllowKudos         bool
		NotificationPopups bool
		DefaultLanguage    string
		StoryLanguages     []string
		Settings           UserSettings
		Role               string
		RolePermissions    []string
	}

	UserSettings struct {
		ColourScheme   string `json:"colour_scheme,omitempty"`
		Font           string `json:"font,omitempty"`
		TextSize       string `json:"text_size,omitempty"`
		ReaderTypeface string `json:"reader_typeface,omitempty"`
		ReaderSize     string `json:"reader_size,omitempty"`
		ReaderMeasure  string `json:"reader_measure,omitempty"`
		ReaderLeading  string `json:"reader_leading,omitempty"`
		ReaderLayout   string `json:"reader_layout,omitempty"`
		EditorMode     string `json:"editor_mode,omitempty"`
		ListView       string `json:"list_view,omitempty"`
	}

	UserStats struct {
		StoryCount    int
		SeriesCount   int
		BookmarkCount int
		UniverseCount int
		FollowerCount int
	}

	UserProfile struct {
		User
		Stats UserStats
	}

	UserAdminDetail struct {
		User
		BannedByUser *User
	}
)

func (u *User) Possessive() string {
	if u == nil {
		return neutralPossessive
	}
	if possessive := strings.TrimSpace(u.PronounPossessive); possessive != "" {
		return possessive
	}
	return neutralPossessive
}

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

func (u *User) MustVerifyEmail(now time.Time) bool {
	if u.EmailVerified {
		return false
	}

	until, err := time.Parse(time.RFC3339, u.VerifyGraceUntil)

	return err != nil || !now.Before(until)
}

func (u *User) ToPrivateFields() *dto.UserPrivateFields {
	return &dto.UserPrivateFields{
		DisplayNameLocked:  u.DisplayNameLocked,
		EmailVerified:      u.EmailVerified,
		VerifyGraceUntil:   u.VerifyGraceUntil,
		EmailNotifications: u.EmailNotifications,
		DefaultProfileTab:  u.DefaultProfileTab,
		Theme:              u.Theme,
		DMsFrom:            u.DMsFrom,
		HideMature:         u.HideMature,
		AllowKudos:         u.AllowKudos,
		NotificationPopups: u.NotificationPopups,
		DOB:                u.DOB,
		DefaultLanguage:    u.DefaultLanguage,
		StoryLanguages:     u.StoryLanguages,
		Permissions:        u.RolePermissions,
		Settings:           u.Settings.ToResponse(),
	}
}

func NewUserSettings(req dto.UserSettings) UserSettings {
	return UserSettings{
		ColourScheme:   req.ColourScheme,
		Font:           req.Font,
		TextSize:       req.TextSize,
		ReaderTypeface: req.ReaderTypeface,
		ReaderSize:     req.ReaderSize,
		ReaderMeasure:  req.ReaderMeasure,
		ReaderLeading:  req.ReaderLeading,
		ReaderLayout:   req.ReaderLayout,
		EditorMode:     req.EditorMode,
		ListView:       req.ListView,
	}
}

func (s UserSettings) ToResponse() dto.UserSettings {
	return dto.UserSettings{
		ColourScheme:   s.ColourScheme,
		Font:           s.Font,
		TextSize:       s.TextSize,
		ReaderTypeface: s.ReaderTypeface,
		ReaderSize:     s.ReaderSize,
		ReaderMeasure:  s.ReaderMeasure,
		ReaderLeading:  s.ReaderLeading,
		ReaderLayout:   s.ReaderLayout,
		EditorMode:     s.EditorMode,
		ListView:       s.ListView,
	}
}

func (p *UserProfile) ToProfileResponse(isSelf bool) *dto.UserProfileResponse {
	u := &p.User

	resp := &dto.UserProfileResponse{
		UserResponse:      *u.ToPublicResponse(),
		Bio:               u.Bio,
		BannerURL:         u.BannerURL,
		BannerPosition:    u.BannerPosition,
		Gender:            u.Gender,
		PronounSubject:    u.PronounSubject,
		PronounPossessive: u.PronounPossessive,
		SocialTwitter:     u.SocialTwitter,
		SocialDiscord:     u.SocialDiscord,
		SocialTumblr:      u.SocialTumblr,
		SocialGithub:      u.SocialGithub,
		SocialBluesky:     u.SocialBluesky,
		SocialFediverse:   u.SocialFediverse,
		Website:           u.Website,
		DMsFrom:           u.DMsFrom,
		EmailPublic:       u.EmailPublic,
		DOBPublic:         u.DOBPublic,
		Stats: dto.UserStatsDTO{
			StoryCount:    p.Stats.StoryCount,
			SeriesCount:   p.Stats.SeriesCount,
			BookmarkCount: p.Stats.BookmarkCount,
			UniverseCount: p.Stats.UniverseCount,
			FollowerCount: p.Stats.FollowerCount,
		},
	}

	if u.EmailPublic || isSelf {
		resp.Email = u.Email
	}
	if u.DOBPublic || isSelf {
		resp.DOB = u.DOB
	}
	if isSelf {
		resp.Private = u.ToPrivateFields()
	}

	return resp
}

func (u *User) ToPublicResponse() *dto.UserResponse {
	return &dto.UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		AvatarURL:   u.AvatarURL,
		Role:        role.Role(u.Role),
		CreatedAt:   u.CreatedAt,
		Banned:      u.BannedAt != nil,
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
