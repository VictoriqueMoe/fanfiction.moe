package spec

import (
	"github.com/google/uuid"
)

type (
	AnnouncementPage struct {
		Limit  int
		Offset int
	}

	NewAnnouncement struct {
		AuthorID uuid.UUID
		Title    string
		Body     string
	}

	AnnouncementUpdate struct {
		ID    uuid.UUID
		Title string
		Body  string
	}

	AnnouncementPin struct {
		ID     uuid.UUID
		Pinned bool
	}
)
