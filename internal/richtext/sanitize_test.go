package richtext

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTMLPolicy_KeepsTextColoursAndDropsAnythingElse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "a hex colour", in: `<p><span style="color: #12ab34">Hi</span></p>`, want: `<p><span style="color: #12ab34">Hi</span></p>`},
		{name: "a short hex colour", in: `<p><span style="color: #f0c">Hi</span></p>`, want: `<p><span style="color: #f0c">Hi</span></p>`},
		{name: "an rgb colour, as the editor writes it", in: `<p><span style="color: rgb(18, 171, 52);">Hi</span></p>`, want: `<p><span style="color: rgb(18, 171, 52)">Hi</span></p>`},
		{name: "an rgb part above 255", in: `<p><span style="color: rgb(256, 0, 0)">Hi</span></p>`, want: `<p><span>Hi</span></p>`},
		{name: "a named colour", in: `<p><span style="color: red">Hi</span></p>`, want: `<p><span>Hi</span></p>`},
		{name: "anything smuggled in after a colour", in: `<p><span style="color: #fff; background: url(https://example.com/x)">Hi</span></p>`, want: `<p><span style="color: #fff">Hi</span></p>`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := HTMLPolicy().Sanitize(tt.in)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPlainText_ReadsTheWordsOutOfABody(t *testing.T) {
	// when
	got := PlainText(`<h2>Big news</h2><p>Fish &amp; chips<br>on <strong>Friday</strong>.</p>`)

	// then
	assert.Equal(t, "Big news Fish & chips on Friday .", got)
}

func TestMarkdownText_ReadsTheWordsOutOfMarkdown(t *testing.T) {
	// when
	got, err := MarkdownText("## Big news\n\nFish & chips on **Friday**, see [the menu](https://example.com).\n\n- one\n- two\n\n<script>x()</script>")

	// then the markup, link targets and raw HTML are left out
	require.NoError(t, err)
	assert.Equal(t, "Big news Fish & chips on Friday , see the menu . one two", got)
}
