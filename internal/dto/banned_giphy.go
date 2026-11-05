package dto

import "time"

type (
	BannedGiphyEntry struct {
		Kind      string    `json:"kind"`
		Value     string    `json:"value"`
		Reason    string    `json:"reason"`
		CreatedAt time.Time `json:"created_at"`
		CreatedBy *string   `json:"created_by,omitempty"`
	}

	BannedGiphyListResponse struct {
		Entries []BannedGiphyEntry `json:"entries"`
	}

	AddBannedGiphyRequest struct {
		Input  string `json:"input"`
		Kind   string `json:"kind,omitempty"`
		Reason string `json:"reason,omitempty"`
	}

	AddBannedGiphyResponse struct {
		Entry BannedGiphyEntry `json:"entry"`
	}
)
