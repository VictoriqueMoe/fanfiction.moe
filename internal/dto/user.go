package dto

import (
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	ResolveUsernamesResponse struct {
		Usernames []string `json:"usernames"`
	}

	UsernameAvailabilityResponse struct {
		Username  string `json:"username"`
		Available bool   `json:"available"`
	}

	UserResponse struct {
		ID          uuid.UUID `json:"id"`
		Username    string    `json:"username"`
		DisplayName string    `json:"display_name"`
		AvatarURL   string    `json:"avatar_url,omitempty"`
		Role        role.Role `json:"role,omitempty"`
		CreatedAt   string    `json:"created_at,omitempty"`
		Banned      bool      `json:"banned,omitempty"`
		BanReason   string    `json:"ban_reason,omitempty"`
		Locked      bool      `json:"locked,omitempty"`
		LockReason  string    `json:"lock_reason,omitempty"`
	}

	UserProfileResponse struct {
		UserResponse
		Bio               string             `json:"bio"`
		BannerURL         string             `json:"banner_url"`
		BannerPosition    float64            `json:"banner_position"`
		Gender            string             `json:"gender"`
		PronounSubject    string             `json:"pronoun_subject"`
		PronounPossessive string             `json:"pronoun_possessive"`
		SocialTwitter     string             `json:"social_twitter"`
		SocialDiscord     string             `json:"social_discord"`
		SocialTumblr      string             `json:"social_tumblr"`
		SocialGithub      string             `json:"social_github"`
		SocialBluesky     string             `json:"social_bluesky"`
		Website           string             `json:"website"`
		DMsFrom           string             `json:"dms_from"`
		Email             string             `json:"email,omitempty"`
		EmailPublic       bool               `json:"email_public"`
		DOB               string             `json:"dob,omitempty"`
		DOBPublic         bool               `json:"dob_public"`
		Stats             UserStatsDTO       `json:"stats"`
		Private           *UserPrivateFields `json:"private,omitempty"`
	}

	UserStatsDTO struct {
		StoryCount    int `json:"story_count"`
		SeriesCount   int `json:"series_count"`
		BookmarkCount int `json:"bookmark_count"`
		UniverseCount int `json:"universe_count"`
		FollowerCount int `json:"follower_count"`
	}

	UserPrivateFields struct {
		DisplayNameLocked  bool         `json:"display_name_locked"`
		EmailVerified      bool         `json:"email_verified"`
		VerifyGraceUntil   string       `json:"verify_grace_until,omitempty"`
		EmailNotifications bool         `json:"email_notifications"`
		DefaultProfileTab  string       `json:"default_profile_tab"`
		Theme              string       `json:"theme"`
		DMsFrom            string       `json:"dms_from"`
		HideMature         bool         `json:"hide_mature"`
		AllowKudos         bool         `json:"allow_kudos"`
		NotificationPopups bool         `json:"notification_popups"`
		DOB                string       `json:"dob,omitempty"`
		DefaultLanguage    string       `json:"default_language"`
		StoryLanguages     []string     `json:"story_languages"`
		Settings           UserSettings `json:"settings"`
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

	SessionResponse struct {
		Authenticated bool               `json:"authenticated"`
		User          *UserResponse      `json:"user,omitempty"`
		Private       *UserPrivateFields `json:"private,omitempty"`
		Permissions   []string           `json:"permissions,omitempty"`
	}

	UpdateProfileRequest struct {
		DisplayName        string   `json:"display_name"`
		Bio                string   `json:"bio"`
		BannerPosition     float64  `json:"banner_position"`
		Gender             string   `json:"gender"`
		PronounSubject     string   `json:"pronoun_subject"`
		PronounPossessive  string   `json:"pronoun_possessive"`
		SocialTwitter      string   `json:"social_twitter"`
		SocialDiscord      string   `json:"social_discord"`
		SocialTumblr       string   `json:"social_tumblr"`
		SocialGithub       string   `json:"social_github"`
		SocialBluesky      string   `json:"social_bluesky"`
		Website            string   `json:"website"`
		EmailPublic        bool     `json:"email_public"`
		EmailNotifications bool     `json:"email_notifications"`
		DefaultProfileTab  string   `json:"default_profile_tab"`
		DMsFrom            string   `json:"dms_from"`
		HideMature         bool     `json:"hide_mature"`
		DOB                string   `json:"dob"`
		DOBPublic          bool     `json:"dob_public"`
		AllowKudos         bool     `json:"allow_kudos"`
		NotificationPopups bool     `json:"notification_popups"`
		DefaultLanguage    string   `json:"default_language"`
		StoryLanguages     []string `json:"story_languages"`
	}

	ChangePasswordRequest struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}

	ForgotPasswordRequest struct {
		Username       string `json:"username"`
		TurnstileToken string `json:"turnstile_token,omitempty"`
	}

	ResetPasswordRequest struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}

	DeleteAccountRequest struct {
		Password string `json:"password"`
	}

	Credentials interface {
		GetUsername() string
		GetPassword() string
	}

	LoginRequest struct {
		Username       string `json:"username"`
		Password       string `json:"password"`
		Remember       bool   `json:"remember"`
		TurnstileToken string `json:"turnstile_token,omitempty"`
	}

	RegisterRequest struct {
		LoginRequest
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
		InviteCode  string `json:"invite_code,omitempty"`
	}

	SetEmailRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	VerifyEmailRequest struct {
		Token string `json:"token"`
	}
)

func (r LoginRequest) GetUsername() string { return r.Username }
func (r LoginRequest) GetPassword() string { return r.Password }
