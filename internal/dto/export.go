package dto

import (
	"github.com/google/uuid"
)

type (
	StoryDownload struct {
		ID          uuid.UUID
		URL         string
		SiteName    string
		Title       string
		Author      string
		Summary     string
		Notes       string
		Rating      string
		Language    string
		Complete    bool
		Words       int
		Warnings    []string
		Fandoms     []string
		Characters  []string
		Genres      []string
		Tags        []string
		PublishedAt string
		UpdatedAt   string
		Chapters    []DownloadChapter
	}

	DownloadChapter struct {
		Title       string
		Body        string
		NotesBefore string
		NotesAfter  string
	}
)
