package dto

import "github.com/google/uuid"

type (
	MediaTypeResponse struct {
		Slug          string `json:"slug"`
		Name          string `json:"name"`
		CategoryCount int    `json:"category_count"`
		StoryCount    int    `json:"story_count"`
	}

	BrowseResponse struct {
		MediaTypes []MediaTypeResponse `json:"media_types"`
		Universes  MediaTypeResponse   `json:"universes"`
	}

	CategorySummaryResponse struct {
		ID         uuid.UUID `json:"id"`
		Name       string    `json:"name"`
		Status     string    `json:"status"`
		Aliases    []string  `json:"aliases"`
		StoryCount int       `json:"story_count"`
	}

	MediaTypeCategoriesResponse struct {
		MediaType  MediaTypeResponse         `json:"media_type"`
		Categories []CategorySummaryResponse `json:"categories"`
	}

	CategoryResponse struct {
		ID         uuid.UUID     `json:"id"`
		Name       string        `json:"name"`
		Kind       string        `json:"kind"`
		MediaType  *string       `json:"media_type"`
		UniverseID *uuid.UUID    `json:"universe_id,omitempty"`
		Owner      *UserResponse `json:"owner,omitempty"`
		Aliases    []string      `json:"aliases"`
		Status     string        `json:"status"`
		MergedInto *uuid.UUID    `json:"merged_into,omitempty"`
		Overview   string        `json:"overview,omitempty"`
	}

	CategoryMatchResponse struct {
		ID        uuid.UUID `json:"id"`
		Name      string    `json:"name"`
		Kind      string    `json:"kind"`
		MediaType *string   `json:"media_type"`
		Status    string    `json:"status"`
		Exact     bool      `json:"exact"`
	}

	CharacterResponse struct {
		ID         uuid.UUID     `json:"id"`
		CategoryID uuid.UUID     `json:"category_id"`
		Name       string        `json:"name"`
		IsOriginal bool          `json:"is_original"`
		Owner      *UserResponse `json:"owner,omitempty"`
		Aliases    []string      `json:"aliases"`
		Status     string        `json:"status"`
	}

	CharacterMatchResponse struct {
		ID         uuid.UUID `json:"id"`
		CategoryID uuid.UUID `json:"category_id"`
		Name       string    `json:"name"`
		IsOriginal bool      `json:"is_original"`
		Status     string    `json:"status"`
		Exact      bool      `json:"exact"`
	}

	CreateCategoryRequest struct {
		Name      string `json:"name"`
		MediaType string `json:"media_type"`
	}

	CreateUniverseRequest struct {
		Name     string `json:"name"`
		Overview string `json:"overview"`
	}

	CreateCharacterRequest struct {
		Name       string `json:"name"`
		IsOriginal bool   `json:"is_original"`
	}

	MergeRequest struct {
		IntoID uuid.UUID `json:"into_id"`
	}
)
