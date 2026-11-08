package dto

import (
	"github.com/google/uuid"
)

type (
	BookmarkRequest struct {
		Notes     string `json:"notes"`
		IsPrivate bool   `json:"is_private"`
		IsRec     bool   `json:"is_rec"`
	}

	BookmarkResponse struct {
		Notes     string `json:"notes"`
		IsPrivate bool   `json:"is_private"`
		IsRec     bool   `json:"is_rec"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	BookmarkItemResponse struct {
		Fanfic   FanficResponse   `json:"fanfic"`
		Bookmark BookmarkResponse `json:"bookmark"`
	}

	BookmarkListResponse struct {
		Bookmarks []BookmarkItemResponse `json:"bookmarks"`
		Total     int                    `json:"total"`
		Limit     int                    `json:"limit"`
		Offset    int                    `json:"offset"`
	}

	SubscriptionResponse struct {
		Kind      string    `json:"kind"`
		ID        uuid.UUID `json:"id"`
		Title     string    `json:"title"`
		Username  string    `json:"username,omitempty"`
		CreatedAt string    `json:"created_at"`
	}

	SubscriptionListResponse struct {
		Subscriptions []SubscriptionResponse `json:"subscriptions"`
		Counts        map[string]int         `json:"counts"`
		Total         int                    `json:"total"`
		Limit         int                    `json:"limit"`
		Offset        int                    `json:"offset"`
	}

	SubscriptionStateResponse struct {
		Subscribed bool `json:"subscribed"`
	}

	CharacterPairingResponse struct {
		PartnerID   uuid.UUID  `json:"partner_id"`
		PartnerName string     `json:"partner_name"`
		StoryCount  int        `json:"story_count"`
		PairingID   *uuid.UUID `json:"pairing_id,omitempty"`
		Following   bool       `json:"following"`
	}

	CharacterPairingListResponse struct {
		Pairings []CharacterPairingResponse `json:"pairings"`
		Total    int                        `json:"total"`
		Limit    int                        `json:"limit"`
		Offset   int                        `json:"offset"`
	}

	SeriesPlaceResponse struct {
		ID        uuid.UUID `json:"id"`
		Title     string    `json:"title"`
		Position  int       `json:"position"`
		PartCount int       `json:"part_count"`
	}

	SeriesRequest struct {
		Title      string `json:"title"`
		Summary    string `json:"summary"`
		IsComplete bool   `json:"is_complete"`
	}

	SeriesStoryRequest struct {
		FanficID uuid.UUID `json:"fanfic_id"`
	}

	SeriesOrderRequest struct {
		FanficIDs []uuid.UUID `json:"fanfic_ids"`
	}

	SeriesResponse struct {
		ID         uuid.UUID        `json:"id"`
		Author     UserResponse     `json:"author"`
		Title      string           `json:"title"`
		Summary    string           `json:"summary"`
		IsComplete bool             `json:"is_complete"`
		StoryCount int              `json:"story_count"`
		Stories    []FanficResponse `json:"stories,omitempty"`
		CreatedAt  string           `json:"created_at"`
		UpdatedAt  string           `json:"updated_at"`
	}

	SeriesListResponse struct {
		Series []SeriesResponse `json:"series"`
		Total  int              `json:"total"`
		Limit  int              `json:"limit"`
		Offset int              `json:"offset"`
	}
)
