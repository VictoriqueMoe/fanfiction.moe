package engines

import (
	"archive/zip"
	"bytes"
	"context"
	"testing"

	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	entry struct {
		name string
		body []byte
	}
)

func zipOf(t *testing.T, entries ...entry) []byte {
	t.Helper()

	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	for _, e := range entries {
		w, err := writer.Create(e.name)
		require.NoError(t, err)
		_, err = w.Write(e.body)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())

	return out.Bytes()
}

func sourceOf(filename string, data []byte) engine.Source {
	return engine.Source{Filename: filename, Content: bytes.NewReader(data), Size: int64(len(data))}
}

func readOne(t *testing.T, e engine.Engine, src engine.Source) engine.Work {
	t.Helper()

	require.True(t, e.Accepts(src), "%s should accept %s", e.Name(), src.Filename)
	works, err := e.Read(context.Background(), src)
	require.NoError(t, err)
	require.Len(t, works, 1)

	return works[0]
}

func chapterTitles(work engine.Work) []string {
	out := make([]string, 0, len(work.Chapters))
	for _, chapter := range work.Chapters {
		out = append(out, chapter.Title)
	}

	return out
}

func TestText_TakesTheTitleFromTheFileAndKeepsParagraphs(t *testing.T) {
	// given
	src := sourceOf("The Lamp Keeper.txt", []byte("First line\nsame paragraph\n\nSecond <paragraph>"))

	// when
	work := readOne(t, NewText(), src)

	// then
	assert.Equal(t, "The Lamp Keeper", work.Title)
	require.Len(t, work.Chapters, 1)
	assert.Equal(t, "<p>First line<br>same paragraph</p><p>Second &lt;paragraph&gt;</p>", work.Chapters[0].Body)
}

func TestMarkdown_UsesTheTopHeadingAsTitleAndTheNextLevelAsChapters(t *testing.T) {
	// given
	src := sourceOf("draft.md", []byte("# Under the Ice\n\n## Arrival\n\nThe *shaft* was cold.\n\n## Winter\n\nNobody went up.\n"))

	// when
	work := readOne(t, NewMarkdown(), src)

	// then
	assert.Equal(t, "Under the Ice", work.Title)
	assert.Equal(t, []string{"Arrival", "Winter"}, chapterTitles(work))
	assert.Contains(t, work.Chapters[0].Body, "<em>shaft</em>")
}

func TestMarkdown_IgnoresAByteOrderMark(t *testing.T) {
	// given a file saved by a Windows editor
	src := sourceOf("notes.md", append([]byte{0xEF, 0xBB, 0xBF}, []byte("# Notes\n\nText.\n")...))

	// when
	work := readOne(t, NewMarkdown(), src)

	// then
	assert.Equal(t, "Notes", work.Title)
}

func docxFile(t *testing.T) []byte {
	t.Helper()

	document := `<?xml version="1.0"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:body>
<w:p><w:pPr><w:pStyle w:val="Titel"/></w:pPr><w:r><w:t>Die Laterne</w:t></w:r></w:p>
<w:p><w:pPr><w:pStyle w:val="berschrift1"/></w:pPr><w:r><w:t>Eins</w:t></w:r></w:p>
<w:p><w:r><w:rPr><w:b/></w:rPr><w:t>Fett</w:t></w:r><w:r><w:t xml:space="preserve"> und normal</w:t></w:r></w:p>
<w:p><w:pPr><w:pStyle w:val="berschrift1"/></w:pPr><w:r><w:t>Zwei</w:t></w:r></w:p>
<w:p><w:r><w:rPr><w:i/></w:rPr><w:t>Kursiv</w:t></w:r></w:p>
</w:body>
</w:document>`
	styles := `<?xml version="1.0"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:style w:styleId="Titel"><w:name w:val="Title"/></w:style>
<w:style w:styleId="berschrift1"><w:name w:val="heading 1"/></w:style>
</w:styles>`

	return zipOf(t, entry{"word/document.xml", []byte(document)}, entry{"word/styles.xml", []byte(styles)})
}

func TestDocx_ReadsLocalisedHeadingStylesAndRunFormatting(t *testing.T) {
	// given a German Word document, whose style ids are not English
	src := sourceOf("laterne.docx", docxFile(t))

	// when
	work := readOne(t, NewDocx(), src)

	// then
	assert.Equal(t, "Die Laterne", work.Title)
	assert.Equal(t, []string{"Eins", "Zwei"}, chapterTitles(work))
	assert.Equal(t, "<p><strong>Fett</strong> und normal</p>", work.Chapters[0].Body)
	assert.Equal(t, "<p><em>Kursiv</em></p>", work.Chapters[1].Body)
}

func TestDocx_KeepsEmbeddedPicturesAsPicturesToUpload(t *testing.T) {
	// given a chapter with a picture paragraph, a picture beside words, and a chapter that is only a picture
	document := `<?xml version="1.0"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture">
<w:body>
<w:p><w:pPr><w:pStyle w:val="Title"/></w:pPr><w:r><w:t>The Tower</w:t></w:r></w:p>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>One</w:t></w:r></w:p>
<w:p><w:r><w:drawing><wp:inline><wp:docPr id="1" name="Picture 1" descr="The tower at dusk"/><a:graphic><a:graphicData><pic:pic><pic:blipFill><a:blip/></pic:blipFill></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>
<w:p><w:r><w:t>Words</w:t></w:r><w:r><w:drawing><wp:inline><wp:docPr id="2" name="Picture 2"/><a:graphic><a:graphicData><pic:pic><pic:blipFill><a:blip/></pic:blipFill></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Two</w:t></w:r></w:p>
<w:p><w:r><w:drawing><wp:inline><wp:docPr id="3" name="Picture 3" descr="A map"/><a:graphic><a:graphicData><pic:pic><pic:blipFill><a:blip/></pic:blipFill></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>
</w:body>
</w:document>`
	styles := `<?xml version="1.0"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:style w:styleId="Title"><w:name w:val="Title"/></w:style>
<w:style w:styleId="Heading1"><w:name w:val="heading 1"/></w:style>
</w:styles>`
	src := sourceOf("tower.docx", zipOf(t, entry{"word/document.xml", []byte(document)}, entry{"word/styles.xml", []byte(styles)}))

	// when
	work := readOne(t, NewDocx(), src)

	// then
	assert.Equal(t, []string{"One", "Two"}, chapterTitles(work))
	assert.Equal(t, `<p><img alt="The tower at dusk"></p><p>Words<img alt=""></p>`, work.Chapters[0].Body)
	assert.Equal(t, `<p><img alt="A map"></p>`, work.Chapters[1].Body)
}

func TestODT_KeepsEmbeddedPicturesAsPicturesToUpload(t *testing.T) {
	// given
	content := `<?xml version="1.0"?>
<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0" xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0" xmlns:xlink="http://www.w3.org/1999/xlink">
<office:body><office:text>
<text:p>Before.</text:p>
<text:p><draw:frame draw:name="Image1"><draw:image xlink:href="Pictures/tower.png"/><svg:title>The tower</svg:title></draw:frame></text:p>
<text:p>After.</text:p>
</office:text></office:body>
</office:document-content>`
	src := sourceOf("tower.odt", zipOf(t,
		entry{"mimetype", []byte("application/vnd.oasis.opendocument.text")},
		entry{"content.xml", []byte(content)},
	))

	// when
	work := readOne(t, NewODT(), src)

	// then the picture's description is not read as story text
	require.Len(t, work.Chapters, 1)
	assert.Equal(t, `<p>Before.</p><p><img alt="The tower"></p><p>After.</p>`, work.Chapters[0].Body)
}

func TestODT_ReadsHeadingsAndStyledSpans(t *testing.T) {
	// given
	content := `<?xml version="1.0"?>
<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0">
<office:automatic-styles>
<style:style style:name="T1" style:family="text"><style:text-properties fo:font-style="italic"/></style:style>
</office:automatic-styles>
<office:body><office:text>
<text:h text:outline-level="1">Part One</text:h>
<text:p>The <text:span text:style-name="T1">lamp</text:span> was lit.</text:p>
<text:h text:outline-level="1">Part Two</text:h>
<text:p>It went out.</text:p>
</office:text></office:body>
</office:document-content>`
	meta := `<?xml version="1.0"?><office:document-meta xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:dc="http://purl.org/dc/elements/1.1/"><office:meta><dc:title>Lamplight</dc:title></office:meta></office:document-meta>`
	src := sourceOf("lamplight.odt", zipOf(t,
		entry{"mimetype", []byte("application/vnd.oasis.opendocument.text")},
		entry{"content.xml", []byte(content)},
		entry{"meta.xml", []byte(meta)},
	))

	// when
	work := readOne(t, NewODT(), src)

	// then
	assert.Equal(t, "Lamplight", work.Title)
	assert.Equal(t, []string{"Part One", "Part Two"}, chapterTitles(work))
	assert.Equal(t, "<p>The <em>lamp</em> was lit.</p>", work.Chapters[0].Body)
}

const ao3Download = `<html><body>
<div id="preface">
<div class="meta">
<dl class="tags">
<dt>Rating:</dt><dd><a href="#">Teen And Up Audiences</a></dd>
<dt>Archive Warning:</dt><dd><a href="#">No Archive Warnings Apply</a></dd>
<dt>Fandom:</dt><dd><a href="#">GOSICK</a></dd>
<dt>Relationship:</dt><dd><a href="#">Kujou Kazuya/Victorique de Blois</a>, <a href="#">Kujou Kazuya &amp; Avril Bradley</a></dd>
<dt>Character:</dt><dd><a href="#">Avril Bradley</a>, <a href="#">Victorique de Blois</a></dd>
<dt>Additional Tags:</dt><dd><a href="#">Slow Burn</a>, <a href="#">Mystery</a></dd>
<dt>Language:</dt><dd>English</dd>
<dt>Stats:</dt><dd>Published: 2020-01-01 Completed: 2020-02-01 Words: 1,234 Chapters: 2/2</dd>
</dl>
<h1>The Grey Wolf's Library</h1>
<div class="byline">by <a rel="author" href="#">someone</a></div>
<p>Summary</p>
<blockquote class="userstuff"><p>A tower full of books.</p></blockquote>
</div>
</div>
<div id="chapters" class="userstuff">
<div class="meta group"><h2 class="heading">Chapter 1: The Stairs</h2>
<p>Chapter Notes</p>
<blockquote class="userstuff"><p>Written for a prompt.</p></blockquote>
<div class="endnote-link">See the end of the chapter for <a href="#endnotes1">more notes</a></div></div>
<div class="userstuff"><p>He climbed.</p></div>
<div class="meta" id="endnotes1"><p>Chapter End Notes</p>
<blockquote class="userstuff"><p>Thanks for reading.</p></blockquote></div>
<div class="meta group"><h2 class="heading">Chapter 2</h2></div>
<div class="userstuff"><p>She waited.</p></div>
</div>
</body></html>`

func TestAO3HTML_MapsTheTagsAndChapters(t *testing.T) {
	// given
	src := sourceOf("Grey_Wolf.html", []byte(ao3Download))

	// when
	work := readOne(t, NewAO3HTML(), src)

	// then
	assert.Equal(t, "The Grey Wolf's Library", work.Title)
	assert.Equal(t, "<p>A tower full of books.</p>", work.Summary)
	assert.Equal(t, "teen", work.Rating)
	assert.Equal(t, []string{"none_apply"}, work.Warnings)
	assert.Equal(t, []engine.Fandom{{Name: "GOSICK"}}, work.Fandoms)
	assert.Equal(t, []string{"Slow Burn", "Mystery"}, work.Tags)
	assert.Equal(t, "English", work.Language)
	assert.True(t, work.Complete)
	assert.Equal(t, []string{"The Stairs", ""}, chapterTitles(work))
	assert.Equal(t, "<p>Written for a prompt.</p>", work.Chapters[0].NotesBefore)
	assert.Equal(t, "<p>Thanks for reading.</p>", work.Chapters[0].NotesAfter)
	assert.Empty(t, work.Chapters[1].NotesBefore)
	assert.Empty(t, work.Chapters[1].NotesAfter)
	require.Len(t, work.Characters, 3)
	assert.Equal(t, "Kujou Kazuya", work.Characters[0].Name)
	assert.Equal(t, "Avril Bradley", work.Characters[2].Name)
	assert.Equal(t, []engine.Pairing{
		{Kind: model.PairingRomantic, Names: []string{"Kujou Kazuya", "Victorique de Blois"}},
		{Kind: model.PairingPlatonic, Names: []string{"Kujou Kazuya", "Avril Bradley"}},
	}, work.Pairings)
}

func epubFile(t *testing.T, publisher string, documents ...string) []byte {
	t.Helper()

	container := `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`
	manifest := ""
	spine := ""
	entries := []entry{
		{"mimetype", []byte("application/epub+zip")},
		{"META-INF/container.xml", []byte(container)},
	}
	for i, document := range documents {
		id := string(rune('a' + i))
		manifest += `<item id="` + id + `" href="text/` + id + `.xhtml" media-type="application/xhtml+xml"/>`
		spine += `<itemref idref="` + id + `"/>`
		entries = append(entries, entry{"OEBPS/text/" + id + ".xhtml", []byte(document)})
	}
	opf := `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" xmlns:dc="http://purl.org/dc/elements/1.1/" version="3.0">
<metadata><dc:title>Station Nine</dc:title><dc:language>en</dc:language><dc:publisher>` + publisher + `</dc:publisher><dc:description>&lt;p&gt;Under the ice.&lt;/p&gt;</dc:description></metadata>
<manifest><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>` + manifest + `</manifest>
<spine>` + spine + `</spine></package>`
	entries = append(entries, entry{"OEBPS/content.opf", []byte(opf)})

	return zipOf(t, entries...)
}

func TestEPUB_ReadsEachSpineDocumentAsAChapter(t *testing.T) {
	// given
	src := sourceOf("station.epub", epubFile(t, "Some Press",
		`<html xmlns="http://www.w3.org/1999/xhtml"><body><h1>Arrival</h1><p>Cold.</p></body></html>`,
		`<html xmlns="http://www.w3.org/1999/xhtml"><body><h1>Winter</h1><p>Colder.</p></body></html>`,
	))

	// when
	work := readOne(t, NewEPUB(), src)

	// then
	assert.False(t, NewAO3EPUB().Accepts(src))
	assert.Equal(t, "Station Nine", work.Title)
	assert.Equal(t, "<p>Under the ice.</p>", work.Summary)
	assert.Equal(t, []string{"Arrival", "Winter"}, chapterTitles(work))
}

func TestAO3EPUB_ReadsTheDownloadSplitAcrossDocuments(t *testing.T) {
	// given AO3's EPUB, which is the HTML download split into files
	split := len(ao3Download) / 2
	cut := bytes.Index([]byte(ao3Download[split:]), []byte(`<div class="meta group"><h2 class="heading">Chapter 2`))
	require.Positive(t, cut)
	first := ao3Download[:split+cut] + "</div></body></html>"
	second := `<html><body><div id="chapters" class="userstuff">` + ao3Download[split+cut:]
	src := sourceOf("wolf.epub", epubFile(t, "Archive of Our Own", first, second))

	// when
	work := readOne(t, NewAO3EPUB(), src)

	// then
	assert.Equal(t, "The Grey Wolf's Library", work.Title)
	assert.Equal(t, "teen", work.Rating)
	assert.Len(t, work.Chapters, 2)
}

func TestBackup_ReadsStoriesCategoriesAndCovers(t *testing.T) {
	// given
	manifest := `{"format":"fanfiction.moe backup","version":1,"stories":[{"title":"Lamps","rating":"general","status":"complete",
"categories":[{"name":"Station Nine-Below","kind":"universe"}],
"characters":[{"name":"Ida Sorensen","category":"Station Nine-Below","is_original":true}],
"cover":"covers/lamps.webp","chapters":[{"title":"One","body":"<p>Lit.</p>"}]}]}`
	src := sourceOf("backup.zip", zipOf(t,
		entry{"fanfiction-moe.json", []byte(manifest)},
		entry{"covers/lamps.webp", []byte("RIFFwebp")},
	))

	// when
	work := readOne(t, NewBackup(), src)

	// then
	assert.Equal(t, "Lamps", work.Title)
	assert.Equal(t, "Station Nine-Below", work.Universe)
	assert.True(t, work.Complete)
	require.Len(t, work.Characters, 1)
	assert.True(t, work.Characters[0].IsOriginal)
	require.NotNil(t, work.Cover)
	assert.Equal(t, "lamps.webp", work.Cover.Filename)
}

func TestBackup_ReadsPairingsFromOldAndNewBackups(t *testing.T) {
	// given an older backup that numbered pairings on the characters, and a newer one that lists them
	old := `{"format":"fanfiction.moe backup","version":1,"stories":[{"title":"Old","chapters":[{"body":"<p>a</p>"}],
"characters":[{"name":"Kazuya","pairing_group":0},{"name":"Victorique","pairing_group":0},{"name":"Avril"}]}]}`
	newer := `{"format":"fanfiction.moe backup","version":1,"stories":[{"title":"New","chapters":[{"body":"<p>a</p>"}],
"characters":[{"name":"Kazuya"},{"name":"Victorique"},{"name":"Avril"}],
"pairings":[{"kind":"romantic","characters":["Kazuya","Victorique"]},{"kind":"platonic","side":true,"characters":["Kazuya","Avril"]}]}]}`

	// when
	oldWork := readOne(t, NewBackup(), sourceOf("old.zip", zipOf(t, entry{"fanfiction-moe.json", []byte(old)})))
	newWork := readOne(t, NewBackup(), sourceOf("new.zip", zipOf(t, entry{"fanfiction-moe.json", []byte(newer)})))

	// then
	assert.Equal(t, []engine.Pairing{{Kind: model.PairingRomantic, Names: []string{"Kazuya", "Victorique"}}}, oldWork.Pairings)
	assert.Equal(t, []engine.Pairing{
		{Kind: model.PairingRomantic, Names: []string{"Kazuya", "Victorique"}},
		{Kind: model.PairingPlatonic, Side: true, Names: []string{"Kazuya", "Avril"}},
	}, newWork.Pairings)
}

func TestBackup_TurnsAnOlderBackupsWrittenTextIntoFormattedText(t *testing.T) {
	// given a backup from before summaries and notes could be formatted, and one from after
	older := `{"format":"fanfiction.moe backup","version":1,"stories":[{"title":"Old","summary":"A <tower>.\n\nA lamp.","notes":"Notes & more",
"chapters":[{"body":"<p>a</p>","notes_before":"Before\nhand","notes_after":"After"}]}]}`
	newer := `{"format":"fanfiction.moe backup","version":2,"stories":[{"title":"New","summary":"<p>A <strong>tower</strong>.</p>",
"chapters":[{"body":"<p>a</p>","notes_before":"<p>Before</p>"}]}]}`

	// when
	oldWork := readOne(t, NewBackup(), sourceOf("old.zip", zipOf(t, entry{"fanfiction-moe.json", []byte(older)})))
	newWork := readOne(t, NewBackup(), sourceOf("new.zip", zipOf(t, entry{"fanfiction-moe.json", []byte(newer)})))

	// then
	assert.Equal(t, "<p>A &lt;tower&gt;.</p><p>A lamp.</p>", oldWork.Summary)
	assert.Equal(t, "<p>Notes &amp; more</p>", oldWork.Notes)
	assert.Equal(t, "<p>Before<br>hand</p>", oldWork.Chapters[0].NotesBefore)
	assert.Equal(t, "<p>After</p>", oldWork.Chapters[0].NotesAfter)
	assert.Equal(t, "<p>A <strong>tower</strong>.</p>", newWork.Summary)
	assert.Equal(t, "<p>Before</p>", newWork.Chapters[0].NotesBefore)
}
