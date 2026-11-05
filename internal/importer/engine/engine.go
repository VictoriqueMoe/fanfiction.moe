package engine

import (
	"context"
)

type (
	Engine interface {
		Name() string
		Accepts(src Source) bool
		Read(ctx context.Context, src Source) ([]Work, error)
	}

	Source struct {
		Filename string
		Data     []byte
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
		Title string
		Body  string
	}

	Cover struct {
		Filename string
		Data     []byte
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
		Characters    []Character
		Chapters      []Chapter
		Cover         *Cover
	}
)
