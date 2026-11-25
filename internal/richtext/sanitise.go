package richtext

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	MaxBytes           = 1 << 20
	WaitingPictureAttr = "data-picture-waiting"
)

type (
	PictureSort struct {
		Kept    []string
		Waiting int
	}

	Format struct {
		policy        func() *bluemonday.Policy
		keepsWordless bool
	}
)

var (
	tagRegex       = regexp.MustCompile(`<[^>]*>`)
	markdown       = goldmark.New()
	waitingRegex   = regexp.MustCompile(`^(https?://[^\s"<>]+)?$`)
	colourRegex    = regexp.MustCompile(`(?i)^(#[0-9a-f]{3}([0-9a-f]{3})?|rgb\(\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*\))$`)
	paragraphBreak = regexp.MustCompile(`\n[ \t]*\n\s*`)
	blockTags      = map[atom.Atom]bool{atom.P: true, atom.Br: true, atom.Blockquote: true, atom.Ul: true, atom.Ol: true, atom.Li: true}
	Rich           = Format{
		policy: sync.OnceValue(func() *bluemonday.Policy {
			p := bluemonday.UGCPolicy()
			p.AllowAttrs("class").OnElements("p", "span", "blockquote", "code", "pre", "div", "h2", "h3", "ul", "ol", "li", "a")
			p.AllowStyles("text-align").MatchingEnum("left", "center", "right", "justify").OnElements("p", "h2", "h3")
			p.AllowStyles("color").Matching(colourRegex).OnElements("span", "p", "h2", "h3")
			p.AllowAttrs(WaitingPictureAttr).Matching(waitingRegex).OnElements("img")
			p.RequireNoFollowOnLinks(true)
			p.RequireNoReferrerOnLinks(true)
			p.AddTargetBlankToFullyQualifiedLinks(true)

			return p
		}),
		keepsWordless: true,
	}
	Simple = Format{
		policy: sync.OnceValue(func() *bluemonday.Policy {
			p := bluemonday.NewPolicy()
			p.AllowElements("p", "br", "strong", "em", "s", "blockquote", "ul", "ol", "li")
			p.AllowAttrs("href").OnElements("a")
			p.AllowURLSchemes("http", "https", "mailto")
			p.RequireParseableURLs(true)
			p.RequireNoFollowOnLinks(true)
			p.RequireNoReferrerOnLinks(true)
			p.AddTargetBlankToFullyQualifiedLinks(true)

			return p
		}),
	}
)

func (f Format) Clean(raw string, limit int) (string, bool) {
	body := strings.TrimSpace(f.policy().Sanitize(raw))
	if !f.keepsWordless && PlainText(body) == "" {
		return "", true
	}

	return body, len(body) <= limit
}

func TextLength(body string) int {
	length := 0
	tokens := xhtml.NewTokenizer(strings.NewReader(body))

	for {
		switch tokens.Next() {
		case xhtml.ErrorToken:
			return length
		case xhtml.TextToken:
			length += utf8.RuneCount(tokens.Text())
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			if name, _ := tokens.TagName(); atom.Lookup(name) == atom.Br {
				length++
			}
		}
	}
}

func FromPlainText(source string) string {
	var out strings.Builder

	for _, paragraph := range paragraphBreak.Split(strings.ReplaceAll(source, "\r\n", "\n"), -1) {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}

		out.WriteString("<p>" + strings.ReplaceAll(html.EscapeString(paragraph), "\n", "<br>") + "</p>")
	}

	return out.String()
}

func SortPictures(body string, ours func(src string) bool) (string, PictureSort) {
	var out strings.Builder
	var sorted PictureSort
	tokens := xhtml.NewTokenizer(strings.NewReader(body))

	for {
		kind := tokens.Next()
		if kind == xhtml.ErrorToken {
			return out.String(), sorted
		}

		raw := bytes.Clone(tokens.Raw())

		if kind == xhtml.StartTagToken || kind == xhtml.SelfClosingTagToken {
			token := tokens.Token()
			if token.DataAtom == atom.Img {
				src := attribute(token, "src")
				if src != "" && ours(src) {
					sorted.Kept = append(sorted.Kept, src)
					out.Write(raw)
					continue
				}

				sorted.Waiting++
				out.WriteString(waitingPicture(token, src))
				continue
			}
		}

		out.Write(raw)
	}
}

func RepointPictures(body string, moved map[string]string) string {
	var out strings.Builder
	tokens := xhtml.NewTokenizer(strings.NewReader(body))

	for {
		kind := tokens.Next()
		if kind == xhtml.ErrorToken {
			return out.String()
		}

		raw := bytes.Clone(tokens.Raw())

		if kind == xhtml.StartTagToken || kind == xhtml.SelfClosingTagToken {
			token := tokens.Token()
			if replacement, ok := moved[attribute(token, "src")]; ok && token.DataAtom == atom.Img {
				for i, attr := range token.Attr {
					if attr.Key == "src" {
						token.Attr[i].Val = replacement
					}
				}

				out.WriteString(token.String())
				continue
			}
		}

		out.Write(raw)
	}
}

func waitingPicture(token xhtml.Token, src string) string {
	source := ""
	if isWebAddress(src) {
		source = src
	} else if earlier := attribute(token, WaitingPictureAttr); isWebAddress(earlier) {
		source = earlier
	}

	marker := xhtml.Token{
		Type:     xhtml.StartTagToken,
		Data:     "img",
		DataAtom: atom.Img,
		Attr:     []xhtml.Attribute{{Key: WaitingPictureAttr, Val: source}, {Key: "alt", Val: attribute(token, "alt")}},
	}

	return marker.String()
}

func isWebAddress(address string) bool {
	parsed, err := url.Parse(address)

	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func attribute(token xhtml.Token, key string) string {
	for _, attr := range token.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}

	return ""
}

func PlainText(body string) string {
	text := html.UnescapeString(tagRegex.ReplaceAllString(body, " "))

	return strings.Join(strings.Fields(text), " ")
}

func Paragraphs(body string) []string {
	var paragraphs []string
	var current strings.Builder
	finish := func() {
		text := strings.Join(strings.Fields(current.String()), " ")
		if text != "" {
			paragraphs = append(paragraphs, text)
		}
		current.Reset()
	}

	tokens := xhtml.NewTokenizer(strings.NewReader(body))
	for {
		switch tokens.Next() {
		case xhtml.ErrorToken:
			finish()

			return paragraphs
		case xhtml.TextToken:
			current.Write(tokens.Text())
		case xhtml.StartTagToken, xhtml.EndTagToken, xhtml.SelfClosingTagToken:
			name, _ := tokens.TagName()
			if blockTags[atom.Lookup(name)] {
				finish()
			}
		}
	}
}

func MarkdownText(source string) (string, error) {
	var rendered bytes.Buffer
	if err := markdown.Convert([]byte(source), &rendered); err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}

	return PlainText(rendered.String()), nil
}
