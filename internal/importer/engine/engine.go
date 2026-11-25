package engine

import (
	"context"
	"io"

	"fanfiction.moe/internal/model"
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
		Name       string
		Fandom     string
		IsOriginal bool
	}

	Pairing struct {
		Kind  model.PairingKind
		Side  bool
		Names []string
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
		Caption  string
	}

	Picture struct {
		Source string
		File   string
		Size   int64
		Open   func() (io.ReadCloser, error)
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
		Anonymous     bool
		Warnings      []string
		Genres        []string
		Tags          []string
		Fandoms       []Fandom
		Universe      string
		NoFandom      bool
		Characters    []Character
		Pairings      []Pairing
		Chapters      []Chapter
		Cover         *Cover
		Pictures      []Picture
	}
)
