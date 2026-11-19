package spec

import (
	"time"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	NewUser struct {
		Username      string
		Email         string
		PasswordHash  string
		DisplayName   string
		AvatarURL     string
		EmailVerified bool
	}

	NewAccount struct {
		User NewUser
		Role role.Role
	}

	NewRegistration struct {
		Account               NewAccount
		InviteCode            string
		VerificationHash      string
		VerificationExpiresAt time.Time
		SessionToken          string
		SessionExpiresAt      time.Time
	}

	PasswordUpdate struct {
		UserID       uuid.UUID
		PasswordHash string
		TokenHash    string
	}

	UserProfileUpdate struct {
		UserID  uuid.UUID
		Profile dto.UpdateProfileRequest
	}

	UserProfileLookup struct {
		Username       string
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
	}

	Reader struct {
		ID          uuid.UUID
		HidesMature bool
		Languages   []string
	}

	UserAvatarUpdate struct {
		UserID    uuid.UUID
		AvatarURL string
	}

	UserBannerUpdate struct {
		UserID    uuid.UUID
		BannerURL string
	}

	UserAppearanceUpdate struct {
		UserID uuid.UUID
		Theme  string
	}

	UserSettingsUpdate struct {
		UserID   uuid.UUID
		Settings model.UserSettings
	}

	AccountDeletion struct {
		UserID uuid.UUID
		Audit  audit.NewEntry
	}

	UserPasswordHashUpdate struct {
		UserID       uuid.UUID
		PasswordHash string
	}

	UserEmailUpdate struct {
		UserID uuid.UUID
		Email  string
	}

	UserDisplayNameUpdate struct {
		UserID      uuid.UUID
		DisplayName string
	}

	UserDisplayNameLockUpdate struct {
		UserID uuid.UUID
		Locked bool
	}

	UserEmailFilter struct {
		Email         string
		ExcludeUserID uuid.UUID
	}

	UserListFilter struct {
		Limit  int
		Offset int
	}

	UserBan struct {
		UserID   uuid.UUID
		BannedBy uuid.UUID
		Reason   string
	}

	UserLock struct {
		UserID   uuid.UUID
		LockedBy uuid.UUID
		Reason   string
	}

	UserEmailVerification struct {
		UserID   uuid.UUID
		Verified bool
	}

	UserEmailConfirmation struct {
		UserID       uuid.UUID
		TokenHash    string
		PendingEmail string
	}
)

func (r Reader) SignedIn() bool {
	return r.ID != uuid.Nil
}
