package richtext

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	maxBytes           = 1 << 20
	WaitingPictureAttr = "data-picture-waiting"
)

type (
	PictureSort struct {
		Kept    []string
		Waiting int
	}
)

var (
	bodyPolicyOnce sync.Once
	bodyPolicy     *bluemonday.Policy
	tagRegex       = regexp.MustCompile(`<[^>]*>`)
	markdown       = goldmark.New()
	waitingRegex   = regexp.MustCompile(`^(https?://[^\s"<>]+)?$`)
	colourRegex    = regexp.MustCompile(`(?i)^(#[0-9a-f]{3}([0-9a-f]{3})?|rgb\(\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*\))$`)
)

func HTMLPolicy() *bluemonday.Policy {
	bodyPolicyOnce.Do(func() {
		p := bluemonday.UGCPolicy()
		p.AllowAttrs("class").OnElements("p", "span", "blockquote", "code", "pre", "div", "h2", "h3", "ul", "ol", "li", "a")
		p.AllowStyles("text-align").MatchingEnum("left", "center", "right", "justify").OnElements("p", "h2", "h3")
		p.AllowStyles("color").Matching(colourRegex).OnElements("span", "p", "h2", "h3")
		p.AllowAttrs(WaitingPictureAttr).Matching(waitingRegex).OnElements("img")
		p.RequireNoFollowOnLinks(true)
		p.RequireNoReferrerOnLinks(true)
		p.AddTargetBlankToFullyQualifiedLinks(true)
		bodyPolicy = p
	})
	return bodyPolicy
}

func Clean(raw string) (string, bool) {
	body := strings.TrimSpace(HTMLPolicy().Sanitize(raw))

	return body, len(body) <= maxBytes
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

func MarkdownText(source string) (string, error) {
	var rendered bytes.Buffer
	if err := markdown.Convert([]byte(source), &rendered); err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}

	return PlainText(rendered.String()), nil
}
