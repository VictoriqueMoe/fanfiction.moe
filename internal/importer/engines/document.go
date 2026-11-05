package engines

import (
	"bytes"
	"html"
	"path/filepath"
	"strings"

	"fanfiction.moe/internal/importer/engine"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	titleBlock = -1
)

type (
	block struct {
		heading int
		text    string
		html    string
	}
)

func titleFromFilename(filename string) string {
	base := filepath.Base(filename)

	return strings.TrimSpace(strings.TrimSuffix(base, filepath.Ext(base)))
}

func paragraph(inner string) block {
	return block{html: "<p>" + inner + "</p>"}
}

func headingBlock(level int, text string) block {
	return block{heading: level, text: strings.TrimSpace(text)}
}

func splitDocument(metaTitle, fallbackTitle string, blocks []block) (string, []engine.Chapter) {
	title := strings.TrimSpace(metaTitle)

	for len(blocks) > 0 && blocks[0].heading == titleBlock {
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
		if strings.TrimSpace(stripTags(chapter.Body)) != "" {
			kept = append(kept, chapter)
		}
	}

	return title, kept
}

func stripTags(fragment string) string {
	node, err := xhtml.Parse(strings.NewReader(fragment))
	if err != nil {
		return fragment
	}

	return textOf(node)
}

func textOf(node *xhtml.Node) string {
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

func innerHTML(node *xhtml.Node) string {
	var out strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		out.WriteString(renderNode(child))
	}

	return strings.TrimSpace(out.String())
}

func headingLevel(a atom.Atom) int {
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

func findFirst(node *xhtml.Node, match func(*xhtml.Node) bool) *xhtml.Node {
	if match(node) {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := findFirst(child, match); found != nil {
			return found
		}
	}

	return nil
}

func findAll(node *xhtml.Node, match func(*xhtml.Node) bool) []*xhtml.Node {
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

func isElement(a atom.Atom) func(*xhtml.Node) bool {
	return func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && n.DataAtom == a
	}
}

func attr(node *xhtml.Node, key string) string {
	for _, a := range node.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

func hasClass(node *xhtml.Node, class string) bool {
	return node.Type == xhtml.ElementNode && strings.Contains(" "+attr(node, "class")+" ", " "+class+" ")
}

func bodyOf(document []byte) (*xhtml.Node, error) {
	root, err := xhtml.Parse(bytes.NewReader(document))
	if err != nil {
		return nil, err
	}

	if body := findFirst(root, isElement(atom.Body)); body != nil {
		return body, nil
	}

	return root, nil
}

func htmlBlocks(body *xhtml.Node) []block {
	var blocks []block
	for child := body.FirstChild; child != nil; child = child.NextSibling {
		switch child.Type {
		case xhtml.TextNode:
			if text := strings.TrimSpace(child.Data); text != "" {
				blocks = append(blocks, paragraph(html.EscapeString(text)))
			}
		case xhtml.ElementNode:
			if level := headingLevel(child.DataAtom); level > 0 {
				blocks = append(blocks, headingBlock(level, textOf(child)))
				continue
			}
			if child.DataAtom == atom.Div || child.DataAtom == atom.Section || child.DataAtom == atom.Article {
				blocks = append(blocks, htmlBlocks(child)...)
				continue
			}
			if child.DataAtom == atom.Script || child.DataAtom == atom.Style {
				continue
			}
			blocks = append(blocks, block{html: renderNode(child)})
		}
	}

	return blocks
}

func textParagraphs(text string) []block {
	normalised := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")

	var blocks []block
	for _, chunk := range strings.Split(normalised, "\n\n") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}

		lines := strings.Split(chunk, "\n")
		for i, line := range lines {
			lines[i] = html.EscapeString(strings.TrimSpace(line))
		}
		blocks = append(blocks, paragraph(strings.Join(lines, "<br>")))
	}

	return blocks
}
