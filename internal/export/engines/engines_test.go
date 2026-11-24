package engines

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"image"
	"image/png"
	"io"
	"strings"
	"testing"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/export/engine"
	importengine "fanfiction.moe/internal/importer/engine"
	importengines "fanfiction.moe/internal/importer/engines"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func story() dto.StoryDownload {
	return dto.StoryDownload{
		ID:         uuid.New(),
		URL:        "https://fanfiction.moe/stories/x",
		SiteName:   "fanfiction.moe",
		Title:      "Lamps & Ladders",
		Author:     "marginalia",
		Summary:    "<p>A tower.<br>A lamp.</p>",
		Rating:     "teen",
		Language:   "en",
		Words:      12,
		Warnings:   []string{"none_apply"},
		Fandoms:    []string{"GOSICK"},
		Characters: []string{"Victorique de Blois"},
		UpdatedAt:  "2026-11-03T10:00:00Z",
		Chapters: []dto.DownloadChapter{
			{Title: "The Stairs", Body: "<p>He climbed<br>and climbed &nbsp; up.</p>"},
			{Body: "<p>She <em>waited</em>.</p>"},
		},
	}
}

func noPictures(source string) (io.ReadCloser, error) {
	return nil, errors.New("no picture at " + source)
}

func lampPicture(t *testing.T) []byte {
	t.Helper()

	var out bytes.Buffer
	require.NoError(t, png.Encode(&out, image.NewRGBA(image.Rect(0, 0, 3, 2))))

	return out.Bytes()
}

func pictured(t *testing.T) (dto.StoryDownload, engine.OpenPicture, []byte) {
	t.Helper()

	lamp := lampPicture(t)
	s := story()
	s.Chapters[0].Body = `<p>Look.</p><img src="/uploads/story-images/lamp_1.png" alt="A lamp"><img src="/uploads/story-images/gone_1.webp" alt=""><p>Then <img data-picture-waiting="https://example.com/x.png" alt="Still to upload"> on.</p><img data-picture-waiting="" alt="">`
	s.Chapters[1].Body = `<p>Again.</p><img src="/uploads/story-images/lamp_1.png" alt="The lamp again" width="120" height="80">`
	s.Pictures = []dto.DownloadPicture{
		{Source: "/uploads/story-images/lamp_1.png", Name: "lamp_1.png", MediaType: "image/png"},
		{Source: "/uploads/story-images/gone_1.webp", Name: "gone_1.webp", MediaType: "image/webp"},
	}
	open := func(source string) (io.ReadCloser, error) {
		if source == "/uploads/story-images/lamp_1.png" {
			return io.NopCloser(bytes.NewReader(lamp)), nil
		}

		return noPictures(source)
	}

	return s, open, lamp
}

func unzip(t *testing.T, data []byte) map[string]string {
	t.Helper()

	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)

	files := map[string]string{}
	for _, file := range reader.File {
		opened, err := file.Open()
		require.NoError(t, err)
		body, err := io.ReadAll(opened)
		require.NoError(t, err)
		require.NoError(t, opened.Close())
		files[file.Name] = string(body)
	}

	require.Equal(t, "mimetype", reader.File[0].Name)
	require.Equal(t, zip.Store, reader.File[0].Method)

	return files
}

func TestEPUB_WritesWellFormedDocumentsWithTheNotice(t *testing.T) {
	// given
	var out bytes.Buffer

	// when
	err := EPUB{}.WriteStory(&out, story(), noPictures)

	// then
	require.NoError(t, err)
	files := unzip(t, out.Bytes())
	assert.Equal(t, "application/epub+zip", files["mimetype"])
	assert.Contains(t, files["OEBPS/content.opf"], "<dc:title>Lamps &amp; Ladders</dc:title>")
	assert.Contains(t, files["OEBPS/title.xhtml"], "train AI")
	assert.Contains(t, files["OEBPS/chapter-1.xhtml"], "<h2>Chapter 1: The Stairs</h2>")
	for name, body := range files {
		if strings.HasSuffix(name, ".xhtml") || strings.HasSuffix(name, ".opf") {
			decoder := xml.NewDecoder(strings.NewReader(body))
			decoder.Strict = true
			for {
				_, err := decoder.Token()
				if err == io.EOF {
					break
				}
				require.NoError(t, err, "%s should be well-formed XML", name)
			}
		}
	}
}

func TestEPUB_ReadsBackThroughTheImporter(t *testing.T) {
	// given
	var out bytes.Buffer
	require.NoError(t, EPUB{}.WriteStory(&out, story(), noPictures))

	// when
	works, err := importengines.NewEPUB().Read(context.Background(), importengine.Source{Filename: "lamps.epub", Content: bytes.NewReader(out.Bytes()), Size: int64(out.Len())})

	// then
	require.NoError(t, err)
	require.Len(t, works, 1)
	assert.Equal(t, "Lamps & Ladders", works[0].Title)
	require.GreaterOrEqual(t, len(works[0].Chapters), 2)
}

func TestEPUB_CarriesTheStorysPicturesInside(t *testing.T) {
	// given
	var out bytes.Buffer
	s, open, lamp := pictured(t)

	// when
	err := EPUB{}.WriteStory(&out, s, open)

	// then the picture that could be read travels in the book once and every chapter points at it
	require.NoError(t, err)
	files := unzip(t, out.Bytes())
	assert.Equal(t, string(lamp), files["OEBPS/pictures/lamp_1.png"])
	assert.Contains(t, files["OEBPS/content.opf"], `<item id="picture-1" href="pictures/lamp_1.png" media-type="image/png"/>`)
	assert.Contains(t, files["OEBPS/chapter-1.xhtml"], `<img src="pictures/lamp_1.png" alt="A lamp"/>`)
	assert.Contains(t, files["OEBPS/chapter-2.xhtml"], `<img src="pictures/lamp_1.png" alt="The lamp again" width="120" height="80"/>`)
	assert.NotContains(t, files, "OEBPS/pictures/gone_1.webp")
	assert.NotContains(t, files["OEBPS/content.opf"], "gone_1.webp")
	assert.NotContains(t, files["OEBPS/chapter-1.xhtml"], "gone_1.webp")
	assert.NotContains(t, files["OEBPS/chapter-1.xhtml"], "data-picture-waiting")
	assert.Contains(t, files["OEBPS/chapter-1.xhtml"], "<p>Then  on.</p>")
}

func TestHTML_BuildsTheStorysPicturesIntoThePage(t *testing.T) {
	// given
	var out bytes.Buffer
	s, open, lamp := pictured(t)

	// when
	err := HTML{}.WriteStory(&out, s, open)

	// then the picture is carried once and shown wherever it is used
	require.NoError(t, err)
	page := out.String()
	encoded := base64.StdEncoding.EncodeToString(lamp)
	assert.Equal(t, 1, strings.Count(page, encoded))
	assert.Contains(t, page, `<image id="ffm-picture-1" width="3" height="2" href="data:image/png;base64,`+encoded+`"/>`)
	assert.Contains(t, page, `<svg class="picture" viewBox="0 0 3 2" width="3" role="img" aria-label="A lamp"><use href="#ffm-picture-1"/></svg>`)
	assert.Contains(t, page, `<svg class="picture" viewBox="0 0 3 2" width="120" role="img" aria-label="The lamp again"><use href="#ffm-picture-1"/></svg>`)
	assert.NotContains(t, page, "gone_1.webp")
	assert.NotContains(t, page, "<img")
	assert.NotContains(t, page, "data-picture-waiting")
}

func TestHTML_WritesOnePageWithEveryChapter(t *testing.T) {
	// given
	var out bytes.Buffer

	// when
	err := HTML{}.WriteStory(&out, story(), noPictures)

	// then
	require.NoError(t, err)
	page := out.String()
	assert.Contains(t, page, "<title>Lamps &amp; Ladders</title>")
	assert.Contains(t, page, "noai")
	assert.Contains(t, page, "<h2>Chapter 2</h2>")
	assert.Contains(t, page, "<em>waited</em>")
	assert.Contains(t, page, "Teen and up")
	assert.Contains(t, page, "<h2>Summary</h2><p>A tower.<br/>A lamp.</p>")
}

func TestHTML_PutsChapterNotesAroundTheirChapter(t *testing.T) {
	// given
	var out bytes.Buffer
	noted := story()
	noted.Chapters[0].NotesBefore = "<p>For &lt;the&gt; prompt.<br>Second line.</p>"
	noted.Chapters[0].NotesAfter = "<p>Thanks.</p>"

	// when
	err := HTML{}.WriteStory(&out, noted, noPictures)

	// then
	require.NoError(t, err)
	page := out.String()
	before := strings.Index(page, "For &lt;the&gt; prompt.<br/>Second line.")
	body := strings.Index(page, "He climbed")
	after := strings.Index(page, "<h3>End notes</h3><p>Thanks.</p>")
	require.Positive(t, before)
	assert.Less(t, before, body)
	assert.Less(t, body, after)
	assert.Equal(t, 1, strings.Count(page, "<h3>End notes</h3>"))
}
