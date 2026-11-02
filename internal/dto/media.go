package dto

type (
	MediaResponse struct {
		ID           int    `json:"id"`
		MediaURL     string `json:"media_url"`
		MediaType    string `json:"media_type"`
		ThumbnailURL string `json:"thumbnail_url,omitempty"`
		Filename     string `json:"filename,omitempty"`
		SortOrder    int    `json:"sort_order"`
		Width        int    `json:"width,omitempty"`
		Height       int    `json:"height,omitempty"`
		IsSpoiler    bool   `json:"is_spoiler,omitempty"`
	}
)
