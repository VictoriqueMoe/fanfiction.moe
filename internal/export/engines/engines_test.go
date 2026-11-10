package engines

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"fanfiction.moe/internal/dto"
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
		Summary:    "A tower.\nA lamp.",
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
	err := EPUB{}.WriteStory(&out, story())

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
	require.NoError(t, EPUB{}.WriteStory(&out, story()))

	// when
	works, err := importengines.NewEPUB().Read(context.Background(), importengine.Source{Filename: "lamps.epub", Content: bytes.NewReader(out.Bytes()), Size: int64(out.Len())})

	// then
	require.NoError(t, err)
	require.Len(t, works, 1)
	assert.Equal(t, "Lamps & Ladders", works[0].Title)
	require.GreaterOrEqual(t, len(works[0].Chapters), 2)
}

func TestHTML_WritesOnePageWithEveryChapter(t *testing.T) {
	// given
	var out bytes.Buffer

	// when
	err := HTML{}.WriteStory(&out, story())

	// then
	require.NoError(t, err)
	page := out.String()
	assert.Contains(t, page, "<title>Lamps &amp; Ladders</title>")
	assert.Contains(t, page, "noai")
	assert.Contains(t, page, "<h2>Chapter 2</h2>")
	assert.Contains(t, page, "<em>waited</em>")
	assert.Contains(t, page, "Teen and up")
}

func TestHTML_PutsChapterNotesAroundTheirChapter(t *testing.T) {
	// given
	var out bytes.Buffer
	noted := story()
	noted.Chapters[0].NotesBefore = "For <the> prompt.\nSecond line."
	noted.Chapters[0].NotesAfter = "Thanks."

	// when
	err := HTML{}.WriteStory(&out, noted)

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
