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

	WranglingStoryResponse struct {
		ID                uuid.UUID `json:"id"`
		Title             string    `json:"title"`
		Status            string    `json:"status"`
		CreatedAt         string    `json:"created_at"`
		AuthorUsername    string    `json:"author_username"`
		AuthorDisplayName string    `json:"author_display_name"`
		Characters        []string  `json:"characters"`
	}

	WranglingStoryListResponse struct {
		Stories []WranglingStoryResponse `json:"stories"`
		Total   int                      `json:"total"`
		Limit   int                      `json:"limit"`
		Offset  int                      `json:"offset"`
	}

	StorySelectionRequest struct {
		FanficIDs  []uuid.UUID `json:"fanfic_ids"`
		Everything bool        `json:"everything"`
		Author     string      `json:"author"`
		Search     string      `json:"search"`
	}

	StoryCharactersRequest struct {
		Selection StorySelectionRequest `json:"selection"`
		TargetID  uuid.UUID             `json:"target_id"`
	}

	StoryCharacterResponse struct {
		ID         uuid.UUID   `json:"id"`
		Name       string      `json:"name"`
		Status     string      `json:"status"`
		Official   bool        `json:"official"`
		StoryCount int         `json:"story_count"`
		Likely     []uuid.UUID `json:"likely"`
	}

	StoryCharacterListResponse struct {
		Stories    int                      `json:"stories"`
		Characters []StoryCharacterResponse `json:"characters"`
	}

	CharacterChoiceRequest struct {
		ID     uuid.UUID  `json:"id"`
		IntoID *uuid.UUID `json:"into_id"`
	}

	MoveStoriesRequest struct {
		Selection  StorySelectionRequest    `json:"selection"`
		TargetID   uuid.UUID                `json:"target_id"`
		Characters []CharacterChoiceRequest `json:"characters"`
	}

	MoveStoriesResponse struct {
		Moved int `json:"moved"`
	}
)
