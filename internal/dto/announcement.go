package dto

import (
	"github.com/google/uuid"
)

type (
	AnnouncementRequest struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}

	AnnouncementPinRequest struct {
		Pinned bool `json:"pinned"`
	}

	AnnouncementResponse struct {
		ID           uuid.UUID     `json:"id"`
		Author       *UserResponse `json:"author"`
		Title        string        `json:"title"`
		Body         string        `json:"body"`
		Excerpt      string        `json:"excerpt"`
		Pinned       bool          `json:"pinned"`
		CommentCount int           `json:"comment_count"`
		CreatedAt    string        `json:"created_at"`
		UpdatedAt    string        `json:"updated_at"`
	}

	AnnouncementListResponse struct {
		Announcements []AnnouncementResponse `json:"announcements"`
		Total         int                    `json:"total"`
		Limit         int                    `json:"limit"`
		Offset        int                    `json:"offset"`
	}

	AnnouncementLatestResponse struct {
		Announcement *AnnouncementResponse `json:"announcement"`
	}

	AnnouncementPublished struct {
		ID       uuid.UUID `json:"id"`
		Title    string    `json:"title"`
		AuthorID uuid.UUID `json:"author_id"`
	}
)
