package model

import (
	"slices"

	"github.com/google/uuid"
)

const (
	ExternalKindAnime ExternalKind = "anime"
	ExternalKindManga ExternalKind = "manga"
	ExternalKindBook  ExternalKind = "book"
	ExternalKindComic ExternalKind = "comic"
	ExternalKindFilm  ExternalKind = "film"
	ExternalKindGame  ExternalKind = "game"
	ExternalKindTV    ExternalKind = "tv"

	ExternalKindComicCharacter ExternalKind = "comic_character"
)

type (
	ExternalKind string

	ExternalRef struct {
		Kind       ExternalKind
		ExternalID string
	}

	ExternalTitle struct {
		ExternalRef
		MediaType  string
		Title      string
		TitleEn    string
		TitleJa    string
		Synonyms   []string
		StartYear  *int
		Popularity int
		Parent     *ExternalRef
		Fetched    bool
		CategoryID *uuid.UUID
		Linked     bool
		CastKeys   []string
		Related    []ExternalRef
	}

	ExternalTitleCounts struct {
		Kind      ExternalKind
		Fetched   int
		Queued    int
		Unfetched int
	}

	ExternalCharacterSource struct {
		Source         string
		SourceID       string
		DetailsFetched bool
		MediaType      string
	}

	ExternalFandom struct {
		ID           uuid.UUID
		FromExternal bool
	}
)

var (
	ExternalKinds = []ExternalKind{ExternalKindAnime, ExternalKindManga, ExternalKindBook, ExternalKindComic, ExternalKindComicCharacter, ExternalKindFilm, ExternalKindGame, ExternalKindTV}

	externalKindMediaTypes = map[ExternalKind]string{
		ExternalKindAnime:          "anime",
		ExternalKindManga:          "anime",
		ExternalKindBook:           "books",
		ExternalKindComic:          "comics",
		ExternalKindComicCharacter: "comics",
		ExternalKindFilm:           "films",
		ExternalKindGame:           "games",
		ExternalKindTV:             "tv",
	}

	externalKindsTiedBySeries = []ExternalKind{ExternalKindBook, ExternalKindComic, ExternalKindComicCharacter, ExternalKindFilm, ExternalKindGame, ExternalKindTV}
)

func (k ExternalKind) MediaType() string {
	return externalKindMediaTypes[k]
}

func (k ExternalKind) TiedBySeries() bool {
	return slices.Contains(externalKindsTiedBySeries, k)
}

func ParseExternalKind(raw string) (ExternalKind, bool) {
	kind := ExternalKind(raw)

	return kind, slices.Contains(ExternalKinds, kind)
}
