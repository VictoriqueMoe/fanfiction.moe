package dto

import (
	"github.com/google/uuid"
)

type (
	UniverseSummaryResponse struct {
		ID             uuid.UUID    `json:"id"`
		Name           string       `json:"name"`
		Tagline        string       `json:"tagline"`
		Owner          UserResponse `json:"owner"`
		StoryCount     int          `json:"story_count"`
		CharacterCount int          `json:"character_count"`
	}

	UniverseListResponse struct {
		Universes []UniverseSummaryResponse `json:"universes"`
		Total     int                       `json:"total"`
		Limit     int                       `json:"limit"`
		Offset    int                       `json:"offset"`
	}

	UniverseUpdateRequest struct {
		Name     string `json:"name"`
		Tagline  string `json:"tagline"`
		Overview string `json:"overview"`
		IsOpen   bool   `json:"is_open"`
	}

	LorePageSummaryResponse struct {
		ID        uuid.UUID `json:"id"`
		Title     string    `json:"title"`
		Position  int       `json:"position"`
		UpdatedAt string    `json:"updated_at"`
	}

	LorePageListResponse struct {
		Pages []LorePageSummaryResponse `json:"pages"`
	}

	LorePageRequest struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}

	LoreOrderRequest struct {
		PageIDs []uuid.UUID `json:"page_ids"`
	}

	LorePageResponse struct {
		ID           uuid.UUID                `json:"id"`
		UniverseID   uuid.UUID                `json:"universe_id"`
		UniverseName string                   `json:"universe_name"`
		OwnerID      uuid.UUID                `json:"owner_id"`
		Title        string                   `json:"title"`
		Body         string                   `json:"body"`
		Position     int                      `json:"position"`
		CreatedAt    string                   `json:"created_at"`
		UpdatedAt    string                   `json:"updated_at"`
		Previous     *LorePageSummaryResponse `json:"previous,omitempty"`
		Next         *LorePageSummaryResponse `json:"next,omitempty"`
	}

	CharacterProfileRequest struct {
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
		Relationships  []CharacterRelationshipResponse `json:"relationships"`
		CanEdit        bool                            `json:"can_edit"`
		DetailsLoading bool                            `json:"details_loading"`
	}

	InspirationResponse struct {
		ID     uuid.UUID    `json:"id"`
		Title  string       `json:"title"`
		Author UserResponse `json:"author"`
	}
)
