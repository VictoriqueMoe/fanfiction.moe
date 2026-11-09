package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseExternalKind_KnowsOnlyTheRegisteredKinds(t *testing.T) {
	tests := []struct {
		name  string
		raw   string
		want  ExternalKind
		known bool
	}{
		{name: "anime", raw: "anime", want: ExternalKindAnime, known: true},
		{name: "manga", raw: "manga", want: ExternalKindManga, known: true},
		{name: "book", raw: "book", want: ExternalKindBook, known: true},
		{name: "comic", raw: "comic", want: ExternalKindComic, known: true},
		{name: "comic character", raw: "comic_character", want: ExternalKindComicCharacter, known: true},
		{name: "film", raw: "film", want: ExternalKindFilm, known: true},
		{name: "game", raw: "game", want: ExternalKindGame, known: true},
		{name: "tv", raw: "tv", want: ExternalKindTV, known: true},
		{name: "a kind nobody registered", raw: "novel", want: "novel", known: false},
		{name: "a different case", raw: "ANIME", want: "ANIME", known: false},
		{name: "empty", raw: "", want: "", known: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got, known := ParseExternalKind(tt.raw)

			// then
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.known, known)
		})
	}
}
