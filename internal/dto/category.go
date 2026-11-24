package dto

import "github.com/google/uuid"

type (
	MediaTypeResponse struct {
		Slug          string `json:"slug"`
		Name          string `json:"name"`
		CategoryCount int    `json:"category_count"`
		StoryCount    int    `json:"story_count"`
		HiddenCount   int    `json:"hidden_count"`
	}

	BrowseResponse struct {
		MediaTypes []MediaTypeResponse `json:"media_types"`
		Universes  MediaTypeResponse   `json:"universes"`
		NoFandom   MediaTypeResponse   `json:"no_fandom"`
	}

	CategorySummaryResponse struct {
		ID            uuid.UUID `json:"id"`
		Name          string    `json:"name"`
		Status        string    `json:"status"`
		Aliases       []string  `json:"aliases"`
		StoryCount    int       `json:"story_count"`
		HiddenCount   int       `json:"hidden_count"`
		FollowerCount int       `json:"follower_count"`
	}

	MediaTypeCategoriesQuery struct {
		Letter    string
		Sort      string
		Direction string
		Search    string
	}

	MediaTypeCategoriesResponse struct {
		MediaType  MediaTypeResponse         `json:"media_type"`
		Categories []CategorySummaryResponse `json:"categories"`
		Total      int                       `json:"total"`
		Limit      int                       `json:"limit"`
		Offset     int                       `json:"offset"`
	}

	CategoryResponse struct {
		ID            uuid.UUID     `json:"id"`
		Name          string        `json:"name"`
		Kind          string        `json:"kind"`
		MediaType     *string       `json:"media_type"`
		UniverseID    *uuid.UUID    `json:"universe_id,omitempty"`
		Owner         *UserResponse `json:"owner,omitempty"`
		Aliases       []string      `json:"aliases"`
		Status        string        `json:"status"`
		MergedInto    *uuid.UUID    `json:"merged_into,omitempty"`
		Overview      string        `json:"overview,omitempty"`
		Tagline       string        `json:"tagline,omitempty"`
		CoverImageURL string        `json:"cover_image_url,omitempty"`
		CoverCaption  string        `json:"cover_caption,omitempty"`
		IsOpen        bool          `json:"is_open"`
		Deleted       bool          `json:"deleted"`
		CanEdit       bool          `json:"can_edit"`
		External      string        `json:"external,omitempty"`

		AlreadyExisted bool `json:"already_existed,omitempty"`
	}

	CreateCategoryRequest struct {
		Name          string `json:"name"`
		MediaType     string `json:"media_type"`
		DifferentWork bool   `json:"different_work"`
	}
)
