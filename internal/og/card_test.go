package og

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/fogleman/gg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestPainter(t *testing.T) *painter {
	t.Helper()

	fonts, err := loadFonts()
	require.NoError(t, err)

	return &painter{fonts: fonts}
}

func TestPainter_DrawsAWideCardWithOrWithoutACover(t *testing.T) {
	cover := image.NewRGBA(image.Rect(0, 0, 400, 600))
	cover.Set(10, 10, color.RGBA{R: 200, A: 255})

	tests := []struct {
		name  string
		card  storyCard
		cover image.Image
	}{
		{name: "with a cover", card: storyCard{Title: "Lamps & Ladders", Author: "Marginalia", Summary: "A tower.", Rating: "teen", Words: 1200, Chapters: 3, Site: "fanfiction.moe"}, cover: cover},
		{name: "without a cover", card: storyCard{Title: "Lamps & Ladders", Author: "Marginalia", Rating: "general", Site: "fanfiction.moe", Seed: "x"}},
		{name: "rated explicit", card: storyCard{Title: "After the Storm", Author: "someone", Rating: "explicit", Restricted: true, Site: "fanfiction.moe"}},
		{name: "a Japanese title", card: storyCard{Title: "図書館塔の灰色狼", Author: "ヴィクトリカ", Summary: "三年間、図書館塔から一歩も出なかった。", Rating: "mature", Site: "fanfiction.moe"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			p := newTestPainter(t)

			// when
			data, err := p.story(tt.card, tt.cover)

			// then
			require.NoError(t, err)
			config, err := jpeg.DecodeConfig(bytes.NewReader(data))
			require.NoError(t, err)
			assert.Equal(t, CardWidth, config.Width)
			assert.Equal(t, CardHeight, config.Height)
		})
	}
}

func TestLines_BreaksTextWithoutSpacesAndKeepsPunctuationOffTheLineStart(t *testing.T) {
	// given
	p := newTestPainter(t)
	dc := gg.NewContext(CardWidth, CardHeight)
	text := "三年間、図書館塔から一歩も出なかった少女。ある日、転校生が誰にも解けない謎を持って階段を上ってくる。"

	// when
	lines, err := p.lines(dc, text, textStyle{typeface: p.fonts.body, size: 26, colour: ink}, 300, 10)

	// then
	require.NoError(t, err)
	assert.Greater(t, len(lines), 1)
	for _, line := range lines {
		assert.False(t, strings.HasPrefix(line, "、") || strings.HasPrefix(line, "。"), line)
	}
	assert.Equal(t, text, strings.Join(lines, ""))
}

func TestLines_EndsTheLastAllowedLineWithAnEllipsis(t *testing.T) {
	// given
	p := newTestPainter(t)
	dc := gg.NewContext(CardWidth, CardHeight)
	style := textStyle{typeface: p.fonts.body, size: 26, colour: ink}

	// when
	lines, err := p.lines(dc, strings.Repeat("a tower and a lamp ", 40), style, 400, 2)

	// then
	require.NoError(t, err)
	require.Len(t, lines, 2)
	assert.True(t, strings.HasSuffix(lines[1], ellipsis))
	width, _ := dc.MeasureString(lines[1])
	assert.LessOrEqual(t, width, 400.0)
}

func TestPlural_GroupsThousands(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{n: 1, want: "1 word"},
		{n: 999, want: "999 words"},
		{n: 48213, want: "48,213 words"},
		{n: 1234567, want: "1,234,567 words"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			// when
			got := plural(tt.n, "word", "words")

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}
