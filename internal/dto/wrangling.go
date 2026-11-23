package dto

import (
	"github.com/google/uuid"
)

type (
	MergeRequest struct {
		IntoID uuid.UUID `json:"into_id"`
	}

	WranglingSimilarResponse struct {
		ID        uuid.UUID `json:"id"`
		Name      string    `json:"name"`
		MediaType string    `json:"media_type,omitempty"`
	}

	WranglingCategoryResponse struct {
		ID         uuid.UUID                  `json:"id"`
		Name       string                     `json:"name"`
		MediaType  string                     `json:"media_type"`
		Status     string                     `json:"status"`
		CreatedBy  string                     `json:"created_by"`
		CreatedAt  string                     `json:"created_at"`
		StoryCount int                        `json:"story_count"`
		Similar    []WranglingSimilarResponse `json:"similar"`
	}

	WranglingCategoryListResponse struct {
		Categories []WranglingCategoryResponse `json:"categories"`
		Total      int                         `json:"total"`
		Limit      int                         `json:"limit"`
		Offset     int                         `json:"offset"`
	}

	WranglingCharacterResponse struct {
		ID           uuid.UUID                  `json:"id"`
		Name         string                     `json:"name"`
		CategoryID   uuid.UUID                  `json:"category_id"`
		CategoryName string                     `json:"category_name"`
		CreatedBy    string                     `json:"created_by"`
		CreatedAt    string                     `json:"created_at"`
		StoryCount   int                        `json:"story_count"`
		Similar      []WranglingSimilarResponse `json:"similar"`
	}

	WranglingCharacterListResponse struct {
		Characters []WranglingCharacterResponse `json:"characters"`
		Total      int                          `json:"total"`
		Limit      int                          `json:"limit"`
		Offset     int                          `json:"offset"`
	}

	RenameRequest struct {
		Name string `json:"name"`
	}

	MediaTypeRequest struct {
		MediaType string `json:"media_type"`
	}

	RejectCategoryRequest struct {
		MoveToID uuid.UUID `json:"move_to_id"`
	}

	MoveCharacterRequest struct {
		CategoryID uuid.UUID `json:"category_id"`
	}
)
