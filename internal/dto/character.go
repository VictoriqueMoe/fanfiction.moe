package dto

import "github.com/google/uuid"

type (
	CharacterResponse struct {
		ID                uuid.UUID     `json:"id"`
		CategoryID        *uuid.UUID    `json:"category_id"`
		Name              string        `json:"name"`
		IsOriginal        bool          `json:"is_original"`
		FanMade           bool          `json:"fan_made"`
		Owner             *UserResponse `json:"owner,omitempty"`
		Aliases           []string      `json:"aliases"`
		Status            string        `json:"status"`
		Description       string        `json:"description,omitempty"`
		ImageURL          string        `json:"image_url,omitempty"`
		ImageThumbnailURL string        `json:"image_thumbnail_url,omitempty"`
		IsOpen            bool          `json:"is_open"`
	}

	CreateCharacterRequest struct {
		Name       string `json:"name"`
		IsOriginal bool   `json:"is_original"`
	}

	CharacterProfileRequest struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Backstory   string `json:"backstory"`
		IsOpen      bool   `json:"is_open"`
	}

	CharacterRelationshipRequest struct {
		RelatedID uuid.UUID `json:"related_id"`
		Label     string    `json:"label"`
	}

	CharacterRelationshipsRequest struct {
		Relationships []CharacterRelationshipRequest `json:"relationships"`
	}

	CharacterRelationshipResponse struct {
		ID        uuid.UUID `json:"id"`
		Name      string    `json:"name"`
		Label     string    `json:"label"`
		Direction string    `json:"direction"`
	}

	CharacterProfileResponse struct {
		CharacterResponse
		Backstory      string                          `json:"backstory"`
		ImageCredit    string                          `json:"image_credit,omitempty"`
		ImageSourceURL string                          `json:"image_source_url,omitempty"`
		Relationships  []CharacterRelationshipResponse `json:"relationships"`
		CanEdit        bool                            `json:"can_edit"`
		CanDelete      bool                            `json:"can_delete"`
		CanMakeCanon   bool                            `json:"can_make_canon"`
		DetailsLoading bool                            `json:"details_loading"`
	}

	CharacterPairingResponse struct {
		PartnerID   uuid.UUID  `json:"partner_id"`
		PartnerName string     `json:"partner_name"`
		Kind        string     `json:"kind"`
		StoryCount  int        `json:"story_count"`
		HiddenCount int        `json:"hidden_count"`
		PairingID   *uuid.UUID `json:"pairing_id,omitempty"`
		Following   bool       `json:"following"`
	}

	CharacterPairingListResponse struct {
		Pairings []CharacterPairingResponse `json:"pairings"`
		Total    int                        `json:"total"`
		Limit    int                        `json:"limit"`
		Offset   int                        `json:"offset"`
	}
)
