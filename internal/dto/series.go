package dto

import (
	"github.com/google/uuid"
)

type (
	FanficSeriesResponse struct {
		ID        uuid.UUID `json:"id"`
		Title     string    `json:"title"`
		Position  int       `json:"position"`
		PartCount int       `json:"part_count"`
	}

	SeriesRequest struct {
		Title        string `json:"title"`
		Summary      string `json:"summary"`
		CoverCaption string `json:"cover_caption"`
		IsComplete   bool   `json:"is_complete"`
	}

	SeriesStoryRequest struct {
		FanficID uuid.UUID `json:"fanfic_id"`
	}

	SeriesOrderRequest struct {
		FanficIDs []uuid.UUID `json:"fanfic_ids"`
	}

	SeriesResponse struct {
		ID            uuid.UUID        `json:"id"`
		Author        UserResponse     `json:"author"`
		Title         string           `json:"title"`
		Summary       string           `json:"summary"`
		CoverImageURL string           `json:"cover_image_url,omitempty"`
		CoverCaption  string           `json:"cover_caption,omitempty"`
		IsComplete    bool             `json:"is_complete"`
		StoryCount    int              `json:"story_count"`
		HiddenCount   int              `json:"hidden_count"`
		Stories       []FanficResponse `json:"stories,omitempty"`
		CreatedAt     string           `json:"created_at"`
		UpdatedAt     string           `json:"updated_at"`
	}

	SeriesListResponse struct {
		Series []SeriesResponse `json:"series"`
		Total  int              `json:"total"`
		Limit  int              `json:"limit"`
		Offset int              `json:"offset"`
	}
)
