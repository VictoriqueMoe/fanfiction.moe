package fanfic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCountWords(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{name: "plain words across paragraphs", body: "<p>The quick brown fox</p><p>jumps over</p>", want: 6},
		{name: "an entity between words keeps them apart", body: "<p>quick&nbsp;brown</p>", want: 2},
		{name: "apostrophes and hyphens stay inside one word", body: "<p>don't stop the well-known song</p>", want: 5},
		{name: "standalone punctuation is not a word", body: "<p>Wait — what ... no</p>", want: 3},
		{name: "every Han, Hiragana and Katakana character counts", body: "<p>図書館のヴィクトリカ</p>", want: 10},
		{name: "mixed scripts count each by its own rule", body: "<p>Victorique は本を読む</p>", want: 6},
		{name: "numbers are words", body: "<p>Chapter 12 begins</p>", want: 3},
		{name: "an empty body has no words", body: "<p></p>", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := countWords(tt.body)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestValidateWarnings(t *testing.T) {
	tests := []struct {
		name    string
		raw     []string
		want    []string
		wantErr error
	}{
		{name: "no choice means the creator chose not to use warnings", raw: nil, want: []string{warningNotChosen}},
		{name: "real warnings are kept once each", raw: []string{"graphic_violence", "graphic_violence", "non_con"}, want: []string{"graphic_violence", "non_con"}},
		{name: "no warnings apply cannot sit beside a real warning", raw: []string{warningNoneApply, "underage"}, wantErr: ErrWarningConflict},
		{name: "an unknown warning is refused", raw: []string{"spiders"}, wantErr: ErrInvalidWarning},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got, err := validateWarnings(tt.raw)

			// then
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestValidateGenres(t *testing.T) {
	// when
	_, tooMany := validateGenres([]string{"Angst", "Drama", "Horror"})
	_, unknown := validateGenres([]string{"Grimdark"})
	got, err := validateGenres([]string{"Mystery", "Mystery", "Romance"})

	// then
	assert.ErrorIs(t, tooMany, ErrTooManyGenres)
	assert.ErrorIs(t, unknown, ErrUnknownGenre)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Mystery", "Romance"}, got)
}
