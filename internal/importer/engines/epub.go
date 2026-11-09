package engines

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines/util"

	xhtml "golang.org/x/net/html"
)

const (
	epubContainer = "META-INF/container.xml"
	epubMime      = "mimetype"
	epubType      = "application/epub+zip"
)

type (
	AO3EPUB struct{}

	EPUB struct{}

	epubContainerXML struct {
		Rootfiles []struct {
			FullPath string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}

	epubPackage struct {
		Metadata struct {
			Titles       []string `xml:"title"`
			Descriptions []string `xml:"description"`
			Languages    []string `xml:"language"`
			Subjects     []string `xml:"subject"`
			Publishers   []string `xml:"publisher"`
			Identifiers  []string `xml:"identifier"`
			Sources      []string `xml:"source"`
		} `xml:"metadata"`
		Manifest []struct {
			ID         string `xml:"id,attr"`
			Href       string `xml:"href,attr"`
			MediaType  string `xml:"media-type,attr"`
			Properties string `xml:"properties,attr"`
		} `xml:"manifest>item"`
		Spine []struct {
			IDRef  string `xml:"idref,attr"`
			Linear string `xml:"linear,attr"`
		} `xml:"spine>itemref"`
	}

	epubBook struct {
		archive   *util.Archive
		pkg       epubPackage
		documents []string
	}
)

func NewAO3EPUB() *AO3EPUB {
	return &AO3EPUB{}
}

func NewEPUB() *EPUB {
	return &EPUB{}
}

func isEPUB(src engine.Source) bool {
	if !util.HasExtension(src.Filename, ".epub") || !util.IsZip(src) {
		return false
	}

	a, err := util.OpenArchive(src)

	return err == nil && a.Has(epubContainer) && a.StartsWith(epubMime, epubType)
}

func readEPUB(src engine.Source) (*epubBook, error) {
	a, err := util.OpenArchive(src)
	if err != nil {
		return nil, err
	}

	var container epubContainerXML
	if err := a.Read(epubContainer, func(r io.Reader) error {
		return xml.NewDecoder(r).Decode(&container)
	}); err != nil || len(container.Rootfiles) == 0 {
		return nil, fmt.Errorf("%w: the EPUB names no package file", engine.ErrUnreadable)
	}

	packagePath := container.Rootfiles[0].FullPath
	book := &epubBook{archive: a}
	if err := a.Read(packagePath, func(r io.Reader) error {
		return xml.NewDecoder(r).Decode(&book.pkg)
	}); err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	hrefs := map[string]string{}
	for _, item := range book.pkg.Manifest {
		if strings.Contains(item.Properties, "nav") || !strings.Contains(item.MediaType, "html") {
			continue
		}
		hrefs[item.ID] = path.Join(path.Dir(packagePath), item.Href)
	}

	for _, ref := range book.pkg.Spine {
		href, ok := hrefs[ref.IDRef]
		if !ok || ref.Linear == "no" || !a.Has(href) {
			continue
		}

		book.documents = append(book.documents, href)
	}

	if len(book.documents) == 0 {
		return nil, engine.ErrEmpty
	}

	return book, nil
}

func (b *epubBook) first(values []string) string {
	if len(values) == 0 {
		return ""
	}

	return strings.TrimSpace(values[0])
}

func (b *epubBook) fromAO3() bool {
	for _, value := range append(append(b.pkg.Metadata.Publishers, b.pkg.Metadata.Identifiers...), b.pkg.Metadata.Sources...) {
		if strings.Contains(strings.ToLower(value), "archiveofourown") || strings.Contains(strings.ToLower(value), "archive of our own") {
			return true
		}
	}

	return slices.ContainsFunc(b.documents, func(href string) bool {
		found := false
		_ = b.archive.Read(href, func(r io.Reader) error {
			found = looksLikeAO3(r)
			return nil
		})

		return found
	})
}

func (b *epubBook) body(href string) (*xhtml.Node, error) {
	var body *xhtml.Node
	err := b.archive.Read(href, func(r io.Reader) error {
		var parseErr error
		body, parseErr = util.BodyOf(r)
		return parseErr
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	return body, nil
}

func (a *AO3EPUB) Name() string {
	return "ao3-epub"
}

func (a *AO3EPUB) Accepts(src engine.Source) bool {
	if !isEPUB(src) {
		return false
	}

	book, err := readEPUB(src)

	return err == nil && book.fromAO3()
}

func (a *AO3EPUB) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	book, err := readEPUB(src)
	if err != nil {
		return nil, err
	}

	var joined strings.Builder
	joined.WriteString("<html><body>")
	for _, document := range book.documents {
		body, err := book.body(document)
		if err != nil {
			return nil, err
		}
		joined.WriteString(util.InnerHTML(body))
	}
	joined.WriteString("</body></html>")

	root, err := xhtml.Parse(strings.NewReader(joined.String()))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	fallback := book.first(book.pkg.Metadata.Titles)
	if fallback == "" {
		fallback = util.TitleFromFilename(src.Filename)
	}

	work, err := readAO3(root, fallback)
	if err != nil {
		return nil, err
	}

	return []engine.Work{work}, nil
}

func (e *EPUB) Name() string {
	return "epub"
}

func (e *EPUB) Accepts(src engine.Source) bool {
	return isEPUB(src)
}

func (e *EPUB) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	book, err := readEPUB(src)
	if err != nil {
		return nil, err
	}

	var chapters []engine.Chapter
	for _, document := range book.documents {
		body, err := book.body(document)
		if err != nil {
			return nil, err
		}

		_, found := util.SplitDocument("", "", util.HTMLBlocks(body))
		for _, chapter := range found {
			if len(found) == 1 && chapter.Title == "" {
				chapter.Title = firstHeading(body)
			}
			chapters = append(chapters, chapter)
		}
	}

	if len(chapters) == 0 {
		return nil, engine.ErrEmpty
	}

	title := book.first(book.pkg.Metadata.Titles)
	if title == "" {
		title = util.TitleFromFilename(src.Filename)
	}

	return []engine.Work{{
		Title:    title,
		Summary:  util.StripTags(book.first(book.pkg.Metadata.Descriptions)),
		Language: book.first(book.pkg.Metadata.Languages),
		Chapters: chapters,
	}}, nil
}

func firstHeading(body *xhtml.Node) string {
	heading := util.FindFirst(body, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && util.HeadingLevel(n.DataAtom) > 0
	})
	if heading == nil {
		return ""
	}

	return util.TextOf(heading)
}
