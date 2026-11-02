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

	UserPrivateFields struct {
		DisplayNameLocked  bool   `json:"display_name_locked"`
		EmailVerified      bool   `json:"email_verified"`
		VerifyGraceUntil   string `json:"verify_grace_until,omitempty"`
		EmailNotifications bool   `json:"email_notifications"`
		DefaultProfileTab  string `json:"default_profile_tab"`
		Theme              string `json:"theme"`
	}

	SessionResponse struct {
		Authenticated bool               `json:"authenticated"`
		User          *UserResponse      `json:"user,omitempty"`
		Private       *UserPrivateFields `json:"private,omitempty"`
		Permissions   []string           `json:"permissions,omitempty"`
	}

	UpdateProfileRequest struct {
		DisplayName        string  `json:"display_name"`
		Bio                string  `json:"bio"`
		AvatarURL          string  `json:"avatar_url"`
		BannerURL          string  `json:"banner_url"`
		BannerPosition     float64 `json:"banner_position"`
		PronounSubject     string  `json:"pronoun_subject"`
		PronounPossessive  string  `json:"pronoun_possessive"`
		SocialTwitter      string  `json:"social_twitter"`
		SocialDiscord      string  `json:"social_discord"`
		SocialTumblr       string  `json:"social_tumblr"`
		SocialGithub       string  `json:"social_github"`
		SocialBluesky      string  `json:"social_bluesky"`
		Website            string  `json:"website"`
		Email              string  `json:"email"`
		EmailPassword      string  `json:"email_password"`
		EmailPublic        bool    `json:"email_public"`
		EmailNotifications bool    `json:"email_notifications"`
		DefaultProfileTab  string  `json:"default_profile_tab"`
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
