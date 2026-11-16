package richtext

import (
	"strings"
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

func TestHTMLPolicy_KeepsThePictureSizeAWriterChose(t *testing.T) {
	// when
	got := HTMLPolicy().Sanitize(`<img src="/uploads/story-images/a_1.webp" alt="A" width="300" height="200" style="width: 300px">`)

	// then
	assert.Equal(t, `<img src="/uploads/story-images/a_1.webp" alt="A" width="300" height="200">`, got)
}

func TestHTMLPolicy_KeepsAWaitingPictureOnlyWithAWebAddress(t *testing.T) {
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
