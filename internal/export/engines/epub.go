package engines

import (
	"archive/zip"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
	"time"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/export/engine"
	"fanfiction.moe/internal/export/engines/util"
	"fanfiction.moe/internal/richtext"
)

const (
	epubStyle = `body{font-family:serif;line-height:1.6}h1,h2{line-height:1.25}dt{font-weight:bold}dd{margin:0 0 .5em}` +
		`.notice{font-size:.9em;font-style:italic}.source{font-size:.9em}img{display:block;max-width:100%;height:auto;margin:1em auto}`
	xhtmlHead = `<?xml version="1.0" encoding="utf-8"?>` + "\n" +
		`<!DOCTYPE html>` + "\n" +
		`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops">` + "\n"
	epubPictureDir = "pictures/"
)

type (
	EPUB struct{}

	epubDocument struct {
		id     string
		href   string
		title  string
		render func() string
	}

	epubFile struct {
		name    string
		content string
	}
)

func (EPUB) Format() engine.Format {
	return engine.FormatEPUB
}

func (EPUB) ContentType() string {
	return "application/epub+zip"
}

func (EPUB) Extension() string {
	return "epub"
}

func xhtmlPage(title, body string) string {
	return xhtmlHead + "<head><meta charset=\"utf-8\"/><title>" + html.EscapeString(title) +
		"</title><link rel=\"stylesheet\" type=\"text/css\" href=\"style.css\"/></head>\n<body>\n" + body + "\n</body>\n</html>\n"
}

func addFile(writer *zip.Writer, name, content string, stored bool) error {
	method := zip.Deflate
	if stored {
		method = zip.Store
	}

	file, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: time.Unix(0, 0).UTC()})
	if err != nil {
		return fmt.Errorf("add %s: %w", name, err)
	}

	if _, err := io.WriteString(file, content); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return nil
}

func addPicture(writer *zip.Writer, name string, picture io.Reader) error {
	file, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store, Modified: time.Unix(0, 0).UTC()})
	if err != nil {
		return fmt.Errorf("add %s: %w", name, err)
	}

	if _, err := io.Copy(file, picture); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return nil
}

func carryPictures(writer *zip.Writer, pictures []dto.DownloadPicture, open engine.OpenPicture) ([]dto.DownloadPicture, error) {
	carried := make([]dto.DownloadPicture, 0, len(pictures))
	for _, picture := range pictures {
		reader, err := open(picture.Source)
		if err != nil {
			continue
		}

		err = addPicture(writer, "OEBPS/"+epubPictureDir+picture.Name, reader)
		_ = reader.Close()
		if err != nil {
			return nil, err
		}

		carried = append(carried, picture)
	}

	return carried, nil
}

func epubDocuments(story dto.StoryDownload, pictures map[string]string) []epubDocument {
	documents := []epubDocument{{id: "title", href: "title.xhtml", title: story.Title, render: func() string {
		return util.TitlePage(story)
	}}}
	for i, chapter := range story.Chapters {
		heading := util.ChapterHeading(story, i)
		title := heading
		if title == "" {
			title = story.Title
		}

		id := "chapter-" + strconv.Itoa(i+1)
		documents = append(documents, epubDocument{id: id, href: id + ".xhtml", title: title, render: func() string {
			body := util.ChapterContent(chapter, pictures)
			if heading == "" {
				return body
			}

			return "<h2>" + html.EscapeString(heading) + "</h2>" + body
		}})
	}

	return documents
}

func packageDocument(story dto.StoryDownload, documents []epubDocument, pictures []dto.DownloadPicture) string {
	var manifest, spine strings.Builder
	for _, document := range documents {
		manifest.WriteString(`<item id="` + document.id + `" href="` + document.href + `" media-type="application/xhtml+xml"/>`)
		spine.WriteString(`<itemref idref="` + document.id + `"/>`)
	}
	for i, picture := range pictures {
		manifest.WriteString(`<item id="picture-` + strconv.Itoa(i+1) + `" href="` + html.EscapeString(epubPictureDir+picture.Name) +
			`" media-type="` + html.EscapeString(picture.MediaType) + `"/>`)
	}

	modified := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	if parsed, err := time.Parse(time.RFC3339, story.UpdatedAt); err == nil {
		modified = parsed.UTC().Format("2006-01-02T15:04:05Z")
	}

	return `<?xml version="1.0" encoding="utf-8"?>` + "\n" +
		`<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="story-id">` +
		`<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">` +
		`<dc:identifier id="story-id">urn:uuid:` + story.ID.String() + `</dc:identifier>` +
		`<dc:title>` + html.EscapeString(story.Title) + `</dc:title>` +
		`<dc:creator>` + html.EscapeString(story.Author) + `</dc:creator>` +
		`<dc:language>` + html.EscapeString(story.Language) + `</dc:language>` +
		`<dc:publisher>` + html.EscapeString(story.SiteName) + `</dc:publisher>` +
		`<dc:source>` + html.EscapeString(story.URL) + `</dc:source>` +
		`<dc:description>` + html.EscapeString(richtext.PlainText(story.Summary)) + `</dc:description>` +
		`<dc:rights>` + html.EscapeString(util.TrainingNotice) + `</dc:rights>` +
		`<meta property="dcterms:modified">` + modified + `</meta>` +
		`</metadata>` +
		`<manifest><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>` +
		`<item id="style" href="style.css" media-type="text/css"/>` + manifest.String() + `</manifest>` +
		`<spine>` + spine.String() + `</spine>` +
		`</package>`
}

func navDocument(story dto.StoryDownload, documents []epubDocument) string {
	var items strings.Builder
	for _, document := range documents {
		items.WriteString(`<li><a href="` + document.href + `">` + html.EscapeString(document.title) + `</a></li>`)
	}

	return xhtmlPage(story.Title, `<nav epub:type="toc" id="toc"><h1>Contents</h1><ol>`+items.String()+`</ol></nav>`)
}

func (EPUB) WriteStory(w io.Writer, story dto.StoryDownload, open engine.OpenPicture) error {
	writer := zip.NewWriter(w)

	if err := addFile(writer, "mimetype", "application/epub+zip", true); err != nil {
		return err
	}

	container := `<?xml version="1.0" encoding="utf-8"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">` +
		`<rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`
	if err := addFile(writer, "META-INF/container.xml", container, false); err != nil {
		return err
	}

	carried, err := carryPictures(writer, story.Pictures, open)
	if err != nil {
		return err
	}

	sources := make(map[string]string, len(story.Pictures))
	for _, picture := range story.Pictures {
		sources[picture.Source] = ""
	}
	for _, picture := range carried {
		sources[picture.Source] = epubPictureDir + picture.Name
	}

	documents := epubDocuments(story, sources)
	files := []epubFile{
		{"OEBPS/content.opf", packageDocument(story, documents, carried)},
		{"OEBPS/nav.xhtml", navDocument(story, documents)},
		{"OEBPS/style.css", epubStyle},
	}
	for _, file := range files {
		if err := addFile(writer, file.name, file.content, false); err != nil {
			return err
		}
	}

	for _, document := range documents {
		if err := addFile(writer, "OEBPS/"+document.href, xhtmlPage(document.title, document.render()), false); err != nil {
			return err
		}
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("close epub: %w", err)
	}

	return nil
}
