package richtext

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRichClean_KeepsTextColoursAndDropsAnythingElse(t *testing.T) {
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
			got := Rich.policy().Sanitize(tt.in)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func ours(src string) bool {
	return strings.HasPrefix(src, "/uploads/story-images/")
}

func TestSortPictures_KeepsOurPicturesAndMarksTheRestForUpload(t *testing.T) {
	// given
	body := `<p>One</p><img src="/uploads/story-images/a.webp" alt="A"><p>Two <img src="https://example.com/x.png" alt="X"> three</p><img src="images/in-the-file.jpg"><img src="/uploads/story-images/b.webp"/>`

	// when
	got, sorted := SortPictures(body, ours)

	// then
	assert.Equal(t, `<p>One</p><img src="/uploads/story-images/a.webp" alt="A"><p>Two <img data-picture-waiting="https://example.com/x.png" alt="X"> three</p><img data-picture-waiting="" alt=""><img src="/uploads/story-images/b.webp"/>`, got)
	assert.Equal(t, PictureSort{Kept: []string{"/uploads/story-images/a.webp", "/uploads/story-images/b.webp"}, Waiting: 2}, sorted)
}

func TestSortPictures_KeepsAPictureStillWaitingAsItWas(t *testing.T) {
	// when
	got, sorted := SortPictures(`<img data-picture-waiting="https://example.com/x.png" alt="X"/>`, ours)

	// then
	assert.Equal(t, `<img data-picture-waiting="https://example.com/x.png" alt="X">`, got)
	assert.Equal(t, 1, sorted.Waiting)
}

func TestSortPictures_ListsNothingForABodyWithoutPictures(t *testing.T) {
	// when
	got, sorted := SortPictures(`<p>Just words &amp; more</p>`, ours)

	// then
	assert.Equal(t, `<p>Just words &amp; more</p>`, got)
	assert.Equal(t, PictureSort{}, sorted)
}

func TestRepointPictures_MovesOnlyTheNamedPictures(t *testing.T) {
	// given
	body := `<p>a</p><img src="/uploads/story-images/old_1.webp" alt="Old"><img src="/uploads/story-images/kept_1.webp" alt="">`
	moved := map[string]string{"/uploads/story-images/old_1.webp": "/uploads/story-images/new_2.webp"}

	// when
	got := RepointPictures(body, moved)

	// then
	assert.Equal(t, `<p>a</p><img src="/uploads/story-images/new_2.webp" alt="Old"><img src="/uploads/story-images/kept_1.webp" alt="">`, got)
}

func TestRichClean_KeepsThePictureSizeAWriterChose(t *testing.T) {
	// when
	got := Rich.policy().Sanitize(`<img src="/uploads/story-images/a_1.webp" alt="A" width="300" height="200" style="width: 300px">`)

	// then
	assert.Equal(t, `<img src="/uploads/story-images/a_1.webp" alt="A" width="300" height="200">`, got)
}

func TestRichClean_KeepsAWaitingPictureOnlyWithAWebAddress(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "a web address", in: `<img data-picture-waiting="https://example.com/x.png" alt="X">`, want: `<img data-picture-waiting="https://example.com/x.png" alt="X">`},
		{name: "no address", in: `<img data-picture-waiting="" alt="">`, want: `<img data-picture-waiting="" alt="">`},
		{name: "a script address", in: `<img data-picture-waiting="javascript:alert(1)" alt="X">`, want: `<img alt="X">`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := Rich.policy().Sanitize(tt.in)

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

func TestSimpleClean_KeepsOnlyTheSimpleFormatting(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "the formatting the editor offers", in: `<p><strong>Bold</strong> <em>italic</em> <s>struck</s></p><blockquote><p>Quoted</p></blockquote><ul><li><p>One</p></li></ul><ol><li><p>Two</p></li></ol><p>Line<br>break</p>`, want: `<p><strong>Bold</strong> <em>italic</em> <s>struck</s></p><blockquote><p>Quoted</p></blockquote><ul><li><p>One</p></li></ul><ol><li><p>Two</p></li></ol><p>Line<br>break</p>`},
		{name: "a link, opened safely in a new tab", in: `<p><a href="https://example.com/page" target="_self" rel="opener">a page</a></p>`, want: `<p><a href="https://example.com/page" rel="nofollow noreferrer noopener" target="_blank">a page</a></p>`},
		{name: "an email link", in: `<p><a href="mailto:someone@example.com">write</a></p>`, want: `<p><a href="mailto:someone@example.com" rel="nofollow noreferrer">write</a></p>`},
		{name: "a script", in: `<p>Hi</p><script>alert(1)</script>`, want: `<p>Hi</p>`},
		{name: "an event handler", in: `<p onclick="alert(1)">Hi</p>`, want: `<p>Hi</p>`},
		{name: "a javascript link", in: `<p><a href="javascript:alert(1)">Hi</a></p>`, want: `<p>Hi</p>`},
		{name: "a data link", in: `<p><a href="data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg==">Hi</a></p>`, want: `<p>Hi</p>`},
		{name: "a picture with a handler", in: `<p>Hi<img src="x" onerror="alert(1)"></p>`, want: `<p>Hi</p>`},
		{name: "a frame", in: `<iframe src="https://example.com"></iframe><p>Hi</p>`, want: `<p>Hi</p>`},
		{name: "styles and classes", in: `<p style="position:fixed" class="evil"><span style="color: red">Hi</span></p>`, want: `<p>Hi</p>`},
		{name: "formatting the editor does not offer, keeping its words", in: `<h2>Title</h2><p><u>under</u> <code>code</code></p><hr>`, want: `Title<p>under code</p>`},
		{name: "an svg", in: `<svg><a xlink:href="javascript:alert(1)"><text>Hi</text></a></svg>`, want: `Hi`},
		{name: "plain text with angle brackets", in: `a < b > c & d`, want: `a &lt; b &gt; c &amp; d`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got, ok := Simple.Clean(tt.in, MaxBytes)

			// then
			assert.True(t, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSimpleClean_GivesNothingBackForABodyWithNoWords(t *testing.T) {
	for _, in := range []string{"", "   ", "<p></p>", "<p><br></p><p> </p>", "<script>alert(1)</script>"} {
		// when
		got, ok := Simple.Clean(in, MaxBytes)

		// then
		assert.True(t, ok)
		assert.Empty(t, got, in)
	}
}

func TestSimpleClean_RefusesABodyOverTheSizeLimit(t *testing.T) {
	// when
	_, ok := Simple.Clean("<p>"+strings.Repeat("a", 20)+"</p>", 26)

	// then
	assert.False(t, ok)
}

func TestClean_KeepsARichBodyWithOnlyAPictureAndAppliesTheGivenLimit(t *testing.T) {
	// given
	picture := `<img src="/uploads/story-images/a_1.webp" alt="">`

	// when
	kept, fits := Rich.Clean("  "+picture+"  ", len(picture))
	_, tooBig := Rich.Clean(picture, len(picture)-1)

	// then
	assert.Equal(t, picture, kept)
	assert.True(t, fits)
	assert.False(t, tooBig)
}

func TestTextLength_CountsWhatReadersSee(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{name: "nothing", in: "", want: 0},
		{name: "letters in formatting", in: `<p><strong>ab</strong>c</p>`, want: 3},
		{name: "an escaped character counts once", in: `<p>a &amp; b</p>`, want: 5},
		{name: "a line break counts once", in: `<p>a<br>b</p>`, want: 3},
		{name: "letters beyond plain ASCII", in: `<p>日本語 é</p>`, want: 5},
		{name: "paragraph breaks do not count", in: `<p>a</p><p>b</p>`, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := TextLength(tt.in)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFromPlainText_TurnsWrittenTextIntoParagraphs(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "nothing", in: "  \n ", want: ""},
		{name: "one line", in: "Hello there", want: "<p>Hello there</p>"},
		{name: "paragraphs and line breaks", in: "One\r\ntwo\n\n\nThree\n \nFour", want: "<p>One<br>two</p><p>Three</p><p>Four</p>"},
		{name: "markup typed as text stays text", in: `<script>alert("x")</script> & 'y'`, want: "<p>&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt; &amp; &#39;y&#39;</p>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := FromPlainText(tt.in)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParagraphs_GivesEachParagraphAndListItemAsItsOwnLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{name: "nothing", in: "", want: nil},
		{name: "one paragraph with formatting", in: "<p>Hello <strong>there</strong>, <em>you</em></p>", want: []string{"Hello there, you"}},
		{name: "paragraphs, line breaks and lists", in: "<p>One<br>two</p><blockquote><p>Quoted</p></blockquote><ul><li>first</li><li>second</li></ul>", want: []string{"One", "two", "Quoted", "first", "second"}},
		{name: "entities become their characters", in: "<p>Tom &amp; Jerry &lt;3</p>", want: []string{"Tom & Jerry <3"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := Paragraphs(tt.in)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}
