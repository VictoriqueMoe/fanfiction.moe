package engine

import (
	"context"
	"io"
)

type (
	Engine interface {
		Name() string
		Accepts(src Source) bool
		Read(ctx context.Context, src Source) ([]Work, error)
	}

	Source struct {
		Filename string
		Content  io.ReaderAt
		Size     int64
	}

	Fandom struct {
		Name      string
		MediaType string
	}

	Character struct {
		Name         string
		Fandom       string
		IsOriginal   bool
		PairingGroup *int
	}

	Chapter struct {
		Title       string
		Body        string
		NotesBefore string
		NotesAfter  string
	}

	Cover struct {
		Filename string
		Size     int64
		Open     func() (io.ReadCloser, error)
	}

	Work struct {
		Title         string
		Summary       string
		Notes         string
		Rating        string
		Language      string
		Complete      bool
		IsOneshot     bool
		Visibility    string
		AllowDownload bool
		Warnings      []string
		Genres        []string
		Tags          []string
		Fandoms       []Fandom
		Universe      string
		NoFandom      bool
		Characters    []Character
		Chapters      []Chapter
		Cover         *Cover
	}
)
