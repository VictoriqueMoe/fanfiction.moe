package util

import (
	"bytes"
	"encoding/xml"
	"html"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"fanfiction.moe/internal/importer/engine"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	TitleBlock = -1
)

type (
	Block struct {
		heading int
		text    string
		html    string
	}
)

func TitleFromFilename(filename string) string {
	base := filepath.Base(filename)

	return strings.TrimSpace(strings.TrimSuffix(base, filepath.Ext(base)))
}

func HasExtension(filename string, extensions ...string) bool {
	ext := strings.ToLower(filepath.Ext(filename))

	return slices.Contains(extensions, ext)
}

func AttrValue(start xml.StartElement, local string) string {
	for _, a := range start.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}

	return ""
}

func HeadingFromName(name string) int {
	lowered := strings.ToLower(strings.TrimSpace(name))
	if lowered == "title" {
		return TitleBlock
	}

	if rest, ok := strings.CutPrefix(lowered, "heading"); ok {
		level, err := strconv.Atoi(strings.TrimSpace(rest))
		if err == nil && level >= 1 && level <= 6 {
			return level
		}
	}

	return 0
}

func MetadataTitle(core io.Reader) string {
	decoder := xml.NewDecoder(core)
	for {
		token, err := decoder.Token()
		if err != nil {
			return ""
		}

		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "title" {
			continue
		}

		var title string
		if err := decoder.DecodeElement(&title, &start); err != nil {
			return ""
		}

		return strings.TrimSpace(title)
	}
}

func Paragraph(inner string) Block {
	return Block{html: "<p>" + inner + "</p>"}
}

func PictureToUpload(alt string) string {
	return `<img alt="` + html.EscapeString(strings.TrimSpace(alt)) + `">`
}

func HeadingBlock(level int, text string) Block {
	return Block{heading: level, text: strings.TrimSpace(text)}
}

func SplitDocument(metaTitle, fallbackTitle string, blocks []Block) (string, []engine.Chapter) {
	title := strings.TrimSpace(metaTitle)

	for len(blocks) > 0 && blocks[0].heading == TitleBlock {
		if title == "" {
			title = blocks[0].text
		}
		blocks = blocks[1:]
	}

	if len(blocks) > 0 && blocks[0].heading > 0 {
		switch {
		case title == "":
			title = blocks[0].text
			blocks = blocks[1:]
		case strings.EqualFold(blocks[0].text, title):
			blocks = blocks[1:]
		}
	}

	if title == "" {
		title = fallbackTitle
	}

	level := 0
	for _, b := range blocks {
		if b.heading > 0 && (level == 0 || b.heading < level) {
			level = b.heading
		}
	}

	var chapters []engine.Chapter
	var body strings.Builder
	current := -1
	flush := func() {
		if current >= 0 {
			chapters[current].Body = strings.TrimSpace(body.String())
		}
		body.Reset()
	}

	for _, b := range blocks {
		if level > 0 && b.heading == level {
			flush()
			chapters = append(chapters, engine.Chapter{Title: b.text})
			current = len(chapters) - 1
			continue
		}

		if current < 0 {
			chapters = append(chapters, engine.Chapter{})
			current = 0
		}

		if b.heading > 0 {
			body.WriteString("<h3>" + html.EscapeString(b.text) + "</h3>")
			continue
		}

		body.WriteString(b.html)
	}
	flush()

	kept := chapters[:0]
	for _, chapter := range chapters {
		if strings.TrimSpace(StripTags(chapter.Body)) != "" || strings.Contains(chapter.Body, "<img") {
			kept = append(kept, chapter)
		}
	}

	return title, kept
}

func StripTags(fragment string) string {
	node, err := xhtml.Parse(strings.NewReader(fragment))
	if err != nil {
		return fragment
	}

	return TextOf(node)
}

func TextOf(node *xhtml.Node) string {
	var out strings.Builder
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			out.WriteString(n.Data)
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)

	return strings.Join(strings.Fields(out.String()), " ")
}

func renderNode(node *xhtml.Node) string {
	var out bytes.Buffer
	if err := xhtml.Render(&out, node); err != nil {
		return ""
	}

	return out.String()
}

func InnerHTML(node *xhtml.Node) string {
	var out strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		out.WriteString(renderNode(child))
	}

	return strings.TrimSpace(out.String())
}

func HeadingLevel(a atom.Atom) int {
	switch a {
	case atom.H1:
		return 1
	case atom.H2:
		return 2
	case atom.H3:
		return 3
	case atom.H4:
		return 4
	case atom.H5:
		return 5
	case atom.H6:
		return 6
	default:
		return 0
	}
}

func FindFirst(node *xhtml.Node, match func(*xhtml.Node) bool) *xhtml.Node {
	if match(node) {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := FindFirst(child, match); found != nil {
			return found
		}
	}

	return nil
}

func FindAll(node *xhtml.Node, match func(*xhtml.Node) bool) []*xhtml.Node {
	var out []*xhtml.Node
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if match(n) {
			out = append(out, n)
			return
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)

	return out
}

func IsElement(a atom.Atom) func(*xhtml.Node) bool {
	return func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && n.DataAtom == a
	}
}

func Attr(node *xhtml.Node, key string) string {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

func HasClass(node *xhtml.Node, class string) bool {
	return node.Type == xhtml.ElementNode && strings.Contains(" "+Attr(node, "class")+" ", " "+class+" ")
}

func BodyOf(document io.Reader) (*xhtml.Node, error) {
	root, err := xhtml.Parse(SkipBOM(document))
	if err != nil {
		return nil, err
	}

	if body := FindFirst(root, IsElement(atom.Body)); body != nil {
		return body, nil
	}

	return root, nil
}

func HTMLBlocks(body *xhtml.Node) []Block {
	var blocks []Block
	for child := body.FirstChild; child != nil; child = child.NextSibling {
		switch child.Type {
		case xhtml.TextNode:
			if text := strings.TrimSpace(child.Data); text != "" {
				blocks = append(blocks, Paragraph(html.EscapeString(text)))
			}
		case xhtml.ElementNode:
			if level := HeadingLevel(child.DataAtom); level > 0 {
				blocks = append(blocks, HeadingBlock(level, TextOf(child)))
				continue
			}
			if child.DataAtom == atom.Div || child.DataAtom == atom.Section || child.DataAtom == atom.Article {
				blocks = append(blocks, HTMLBlocks(child)...)
				continue
			}
			if child.DataAtom == atom.Script || child.DataAtom == atom.Style {
				continue
			}
			blocks = append(blocks, Block{html: renderNode(child)})
		}
	}

	return blocks
}

func TextParagraphs(text string) []Block {
	normalised := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")

	var blocks []Block
	for chunk := range strings.SplitSeq(normalised, "\n\n") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}

		lines := strings.Split(chunk, "\n")
		for i, line := range lines {
			lines[i] = html.EscapeString(strings.TrimSpace(line))
		}
		blocks = append(blocks, Paragraph(strings.Join(lines, "<br>")))
	}

	return blocks
}
