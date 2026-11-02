package dto

import "github.com/google/uuid"

type (
	BlockedUserResponse struct {
		ID          uuid.UUID `json:"id"`
		Username    string    `json:"username"`
		DisplayName string    `json:"display_name"`
		AvatarURL   string    `json:"avatar_url"`
		BlockedAt   string    `json:"blocked_at"`
	}

	BlockedUsersResponse struct {
		Users []BlockedUserResponse `json:"users"`
	}

	BlockStatusResponse struct {
		Blocking  bool `json:"blocking"`
		BlockedBy bool `json:"blocked_by"`
	}
)
