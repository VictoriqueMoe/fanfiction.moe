package dto

import (
	"fanfiction.moe/internal/role"

	"github.com/google/uuid"
)

type (
	AdminUserItem struct {
		ID          uuid.UUID `json:"id"`
		Username    string    `json:"username"`
		DisplayName string    `json:"display_name"`
		AvatarURL   string    `json:"avatar_url"`
		Role        role.Role `json:"role,omitempty"`
		Banned      bool      `json:"banned"`
		Locked      bool      `json:"locked"`
		CreatedAt   string    `json:"created_at"`
	}

	AdminUserListResponse struct {
		Users  []AdminUserItem `json:"users"`
		Total  int             `json:"total"`
		Limit  int             `json:"limit"`
		Offset int             `json:"offset"`
	}

	AdminUserDetailResponse struct {
		AdminUserItem
		Email             string        `json:"email,omitempty"`
		EmailVerified     bool          `json:"email_verified"`
		DisplayNameLocked bool          `json:"display_name_locked"`
		BanReason         string        `json:"ban_reason,omitempty"`
		BannedAt          string        `json:"banned_at,omitempty"`
		BannedBy          *UserResponse `json:"banned_by,omitempty"`
		LockReason        string        `json:"lock_reason,omitempty"`
		LockedAt          string        `json:"locked_at,omitempty"`
	}

	AuditLogEntryResponse struct {
		ID              int        `json:"id"`
		ActorID         uuid.UUID  `json:"actor_id"`
		ActorName       string     `json:"actor_name"`
		Action          string     `json:"action"`
		TargetType      string     `json:"target_type"`
		TargetID        string     `json:"target_id"`
		Details         string     `json:"details"`
		CreatedAt       string     `json:"created_at"`
		SubjectID       *uuid.UUID `json:"subject_id,omitempty"`
		SubjectName     string     `json:"subject_name,omitempty"`
		SubjectUsername string     `json:"subject_username,omitempty"`
	}

	AuditLogListResponse struct {
		Entries []AuditLogEntryResponse `json:"entries"`
		Total   int                     `json:"total"`
		Limit   int                     `json:"limit"`
		Offset  int                     `json:"offset"`
	}

	SettingsResponse struct {
		Settings map[string]string `json:"settings"`
	}

	UpdateSettingsRequest struct {
		Settings map[string]string `json:"settings"`
	}

	SetRoleRequest struct {
		Role string `json:"role"`
	}

	BanUserRequest struct {
		Reason string `json:"reason"`
	}

	LockUserRequest struct {
		Reason string `json:"reason"`
	}

	AdminSetEmailRequest struct {
		Email string `json:"email"`
	}

	AdminSetDisplayNameRequest struct {
		DisplayName string `json:"display_name"`
	}

	AdminSetDisplayNameLockRequest struct {
		Locked bool `json:"locked"`
	}

	AdminResetPasswordResponse struct {
		Password string `json:"password"`
	}

	InviteResponse struct {
		Code      string     `json:"code"`
		CreatedBy uuid.UUID  `json:"created_by"`
		UsedBy    *uuid.UUID `json:"used_by,omitempty"`
		UsedAt    *string    `json:"used_at,omitempty"`
		CreatedAt string     `json:"created_at"`
	}

	InviteListResponse struct {
		Invites []InviteResponse `json:"invites"`
		Total   int              `json:"total"`
		Limit   int              `json:"limit"`
		Offset  int              `json:"offset"`
	}

	PermissionCatalogueItem struct {
		Permission string `json:"permission"`
		Label      string `json:"label"`
	}

	RolePermissionsItem struct {
		Role        string   `json:"role"`
		Label       string   `json:"label"`
		Permissions []string `json:"permissions"`
	}

	PermissionSettingsResponse struct {
		Permissions []PermissionCatalogueItem `json:"permissions"`
		Roles       []RolePermissionsItem     `json:"roles"`
	}

	UpdatePermissionsRequest struct {
		Permissions []string `json:"permissions"`
	}

	SiteInfoResponse struct {
		SiteName           string `json:"site_name"`
		SiteDescription    string `json:"site_description"`
		RegistrationType   string `json:"registration_type"`
		DefaultTheme       string `json:"default_theme"`
		MaintenanceMode    bool   `json:"maintenance_mode"`
		MaintenanceTitle   string `json:"maintenance_title"`
		MaintenanceMessage string `json:"maintenance_message"`
		TurnstileEnabled   bool   `json:"turnstile_enabled"`
		TurnstileSiteKey   string `json:"turnstile_site_key"`
		EmailEnabled       bool   `json:"email_enabled"`
		MaxAttachments     int    `json:"max_attachments"`
		Version            string `json:"version"`
	}
)
