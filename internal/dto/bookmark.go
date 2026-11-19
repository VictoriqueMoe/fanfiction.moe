package dto

type (
	BookmarkRequest struct {
		Notes     string `json:"notes"`
		IsPrivate bool   `json:"is_private"`
		IsRec     bool   `json:"is_rec"`
	}

	BookmarkResponse struct {
		Notes     string `json:"notes"`
		IsPrivate bool   `json:"is_private"`
		IsRec     bool   `json:"is_rec"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	BookmarkItemResponse struct {
		Fanfic   FanficResponse   `json:"fanfic"`
		Bookmark BookmarkResponse `json:"bookmark"`
	}

	BookmarkListResponse struct {
		Bookmarks   []BookmarkItemResponse `json:"bookmarks"`
		Total       int                    `json:"total"`
		HiddenCount int                    `json:"hidden_count"`
		Limit       int                    `json:"limit"`
		Offset      int                    `json:"offset"`
	}
)
