package dto

import (
	"github.com/google/uuid"
)

type (
	SuggestionRequest struct {
		Body string `json:"body"`
	}

	SuggestionStatusRequest struct {
		Status string `json:"status"`
	}

	SuggestionResponse struct {
		ID         uuid.UUID    `json:"id"`
		Author     UserResponse `json:"author"`
		Body       string       `json:"body"`
		Status     string       `json:"status"`
		ResolvedAt *string      `json:"resolved_at,omitempty"`
		CreatedAt  string       `json:"created_at"`
	}

	SuggestionListResponse struct {
		Suggestions []SuggestionResponse `json:"suggestions"`
		Total       int                  `json:"total"`
		Limit       int                  `json:"limit"`
		Offset      int                  `json:"offset"`
	}
)
