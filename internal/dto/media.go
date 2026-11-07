package dto

type (
	MediaResponse struct {
		ID        int    `json:"id"`
		MediaURL  string `json:"media_url"`
		Filename  string `json:"filename,omitempty"`
		SortOrder int    `json:"sort_order"`
		Width     int    `json:"width,omitempty"`
		Height    int    `json:"height,omitempty"`
		IsSpoiler bool   `json:"is_spoiler,omitempty"`
	}
)
