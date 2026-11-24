package dto

import (
	"github.com/google/uuid"
)

type (
	CreateUniverseRequest struct {
		Name         string `json:"name"`
		Overview     string `json:"overview"`
		CoverCaption string `json:"cover_caption"`
	}

	UniverseSummaryResponse struct {
		ID             uuid.UUID    `json:"id"`
		Name           string       `json:"name"`
		Tagline        string       `json:"tagline"`
		CoverImageURL  string       `json:"cover_image_url,omitempty"`
		Owner          UserResponse `json:"owner"`
		StoryCount     int          `json:"story_count"`
		HiddenCount    int          `json:"hidden_count"`
		CharacterCount int          `json:"character_count"`
	}

	UniverseListResponse struct {
		Universes []UniverseSummaryResponse `json:"universes"`
		Total     int                       `json:"total"`
		Limit     int                       `json:"limit"`
		Offset    int                       `json:"offset"`
	}

	UniverseUpdateRequest struct {
		Name         string `json:"name"`
		Tagline      string `json:"tagline"`
		Overview     string `json:"overview"`
		CoverCaption string `json:"cover_caption"`
		IsOpen       bool   `json:"is_open"`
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
)
