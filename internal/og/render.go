package og

import (
	"bytes"
	"html"
	"regexp"
	"strconv"
	"strings"
)

type (
	rewrite struct {
		pattern *regexp.Regexp
		pick    func(Meta) string
	}
)

const (
	headClose = "</head>"
	largeCard = "summary_large_image"
)

var (
	titleTag = regexp.MustCompile(`(?s)<title>.*?</title>`)

	rewrites = []rewrite{
		{pattern: regexp.MustCompile(`(<meta\s+name="description"\s+content=")[^"]*(")`), pick: func(m Meta) string { return m.Description }},
		{pattern: regexp.MustCompile(`(<meta\s+name="robots"\s+content=")[^"]*(")`), pick: func(m Meta) string { return m.Robots }},
		{pattern: regexp.MustCompile(`(<link\s+rel="canonical"\s+href=")[^"]*(")`), pick: func(m Meta) string { return m.Canonical }},
		{pattern: regexp.MustCompile(`(<meta\s+property="og:url"\s+content=")[^"]*(")`), pick: func(m Meta) string { return m.Canonical }},
		{pattern: regexp.MustCompile(`(<meta\s+property="og:type"\s+content=")[^"]*(")`), pick: func(m Meta) string { return m.Type }},
		{pattern: regexp.MustCompile(`(<meta\s+name="twitter:card"\s+content=")[^"]*(")`), pick: twitterCard},
		{pattern: regexp.MustCompile(`(<meta\s+property="og:title"\s+content=")[^"]*(")`), pick: func(m Meta) string { return m.Title }},
		{pattern: regexp.MustCompile(`(<meta\s+property="og:description"\s+content=")[^"]*(")`), pick: func(m Meta) string { return m.Description }},
		{pattern: regexp.MustCompile(`(<meta\s+name="twitter:title"\s+content=")[^"]*(")`), pick: func(m Meta) string { return m.Title }},
		{pattern: regexp.MustCompile(`(<meta\s+name="twitter:description"\s+content=")[^"]*(")`), pick: func(m Meta) string { return m.Description }},
	}
)

func Render(shell []byte, meta Meta) []byte {
	rendered := shell
	if meta.Title != "" {
		rendered = titleTag.ReplaceAllLiteral(rendered, []byte("<title>"+html.EscapeString(meta.Title)+"</title>"))
	}

	for _, tag := range rewrites {
		value := tag.pick(meta)
		if value == "" {
			continue
		}

		literal := strings.ReplaceAll(html.EscapeString(value), "$", "$$")
		rendered = tag.pattern.ReplaceAll(rendered, []byte("${1}"+literal+"${2}"))
	}

	if meta.Image != "" {
		rendered = bytes.Replace(rendered, []byte(headClose), []byte(imageTags(meta)+headClose), 1)
	}

	return rendered
}

func imageTags(meta Meta) string {
	var tags strings.Builder
	image := html.EscapeString(meta.Image)
	tags.WriteString(`<meta property="og:image" content="` + image + `" />`)
	tags.WriteString(`<meta name="twitter:image" content="` + image + `" />`)

	if meta.ImageWidth > 0 && meta.ImageHeight > 0 {
		tags.WriteString(`<meta property="og:image:width" content="` + strconv.Itoa(meta.ImageWidth) + `" />`)
		tags.WriteString(`<meta property="og:image:height" content="` + strconv.Itoa(meta.ImageHeight) + `" />`)
	}

	if meta.ImageAlt != "" {
		alt := html.EscapeString(meta.ImageAlt)
		tags.WriteString(`<meta property="og:image:alt" content="` + alt + `" />`)
		tags.WriteString(`<meta name="twitter:image:alt" content="` + alt + `" />`)
	}

	return tags.String()
}

func twitterCard(meta Meta) string {
	if meta.Image != "" && (meta.WideImage || meta.ImageWidth > meta.ImageHeight) {
		return largeCard
	}

	return ""
}
