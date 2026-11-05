package engines

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strings"

	"fanfiction.moe/internal/importer/engine"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	maxPairingGroups = 2
)

var (
	ao3Ratings = map[string]string{
		"general audiences":     "general",
		"teen and up audiences": "teen",
		"mature":                "mature",
		"explicit":              "explicit",
		"not rated":             "not_rated",
	}

	ao3Warnings = map[string]string{
		"no archive warnings apply":                 "none_apply",
		"creator chose not to use archive warnings": "choose_not_to_use",
		"choose not to use archive warnings":        "choose_not_to_use",
		"graphic depictions of violence":            "graphic_violence",
		"major character death":                     "major_character_death",
		"rape/non-con":                              "non_con",
		"underage":                                  "underage",
		"underage sex":                              "underage",
	}

	chapterHeading = regexp.MustCompile(`(?i)^chapter\s+\d+\s*(?::\s*(.*))?$`)
	chapterCount   = regexp.MustCompile(`Chapters:\s*(\d+)/(\d+)`)
)

type (
	AO3HTML struct{}
)

func NewAO3HTML() *AO3HTML {
	return &AO3HTML{}
}

func looksLikeAO3(data []byte) bool {
	return bytes.Contains(data, []byte(`id="preface"`)) && bytes.Contains(data, []byte(`class="tags"`))
}

func (a *AO3HTML) Name() string {
	return "ao3-html"
}

func (a *AO3HTML) Accepts(src engine.Source) bool {
	return hasExtension(src.Filename, ".html", ".htm") && looksLikeAO3(src.Data)
}

func (a *AO3HTML) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	root, err := xhtml.Parse(bytes.NewReader(bytes.TrimPrefix(src.Data, utf8BOM)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	work, err := readAO3(root, titleFromFilename(src.Filename))
	if err != nil {
		return nil, err
	}

	return []engine.Work{work}, nil
}

func ao3Tags(preface *xhtml.Node) map[string][]string {
	tags := map[string][]string{}

	list := findFirst(preface, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && n.DataAtom == atom.Dl && hasClass(n, "tags")
	})
	if list == nil {
		return tags
	}

	key := ""
	for child := list.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xhtml.ElementNode {
			continue
		}

		switch child.DataAtom {
		case atom.Dt:
			key = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(textOf(child)), ":"))
		case atom.Dd:
			links := findAll(child, isElement(atom.A))
			if len(links) > 0 {
				for _, link := range links {
					if value := textOf(link); value != "" {
						tags[key] = append(tags[key], value)
					}
				}
				continue
			}
			for _, part := range strings.Split(textOf(child), ",") {
				if value := strings.TrimSpace(part); value != "" {
					tags[key] = append(tags[key], value)
				}
			}
		}
	}

	return tags
}

func ao3Labelled(preface *xhtml.Node, label string) string {
	var found string
	for _, p := range findAll(preface, isElement(atom.P)) {
		if !strings.EqualFold(textOf(p), label) {
			continue
		}
		for next := p.NextSibling; next != nil; next = next.NextSibling {
			if next.Type != xhtml.ElementNode {
				continue
			}
			if next.DataAtom == atom.Blockquote {
				found = innerHTML(next)
			}
			break
		}
		if found != "" {
			return found
		}
	}

	return ""
}

func ao3Characters(tags map[string][]string) []engine.Character {
	var characters []engine.Character
	seen := map[string]bool{}
	group := 0

	add := func(name string, pairing *int) {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			return
		}
		seen[key] = true
		characters = append(characters, engine.Character{Name: name, PairingGroup: pairing})
	}

	for _, relationship := range tags["relationship"] {
		if strings.Contains(relationship, "/") && group < maxPairingGroups {
			group++
			pairing := group
			for _, name := range strings.Split(relationship, "/") {
				add(name, &pairing)
			}
			continue
		}
		for _, name := range strings.Split(strings.ReplaceAll(relationship, "/", "&"), "&") {
			add(name, nil)
		}
	}

	for _, name := range tags["character"] {
		add(name, nil)
	}

	return characters
}

func ao3ChapterTitle(heading string) string {
	heading = strings.TrimSpace(heading)
	if match := chapterHeading.FindStringSubmatch(heading); match != nil {
		return strings.TrimSpace(match[1])
	}

	return heading
}

func ao3Chapters(container *xhtml.Node) []engine.Chapter {
	var chapters []engine.Chapter
	title := ""
	sawHeading := false

	for child := container.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xhtml.ElementNode {
			continue
		}

		if hasClass(child, "meta") {
			if heading := findFirst(child, func(n *xhtml.Node) bool {
				return n.Type == xhtml.ElementNode && headingLevel(n.DataAtom) > 0
			}); heading != nil {
				title = ao3ChapterTitle(textOf(heading))
				sawHeading = true
			}
			continue
		}

		if child.DataAtom == atom.Div && hasClass(child, "userstuff") {
			chapters = append(chapters, engine.Chapter{Title: title, Body: innerHTML(child)})
			title = ""
		}
	}

	if !sawHeading && len(chapters) == 0 {
		if body := innerHTML(container); strings.TrimSpace(stripTags(body)) != "" {
			chapters = append(chapters, engine.Chapter{Body: body})
		}
	}

	return chapters
}

func readAO3(root *xhtml.Node, fallbackTitle string) (engine.Work, error) {
	preface := findFirst(root, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && attr(n, "id") == "preface"
	})
	if preface == nil {
		preface = root
	}

	tags := ao3Tags(preface)

	work := engine.Work{
		Title:      fallbackTitle,
		Summary:    stripTags(ao3Labelled(preface, "Summary")),
		Notes:      stripTags(ao3Labelled(preface, "Notes")),
		Tags:       tags["additional tags"],
		Characters: ao3Characters(tags),
	}

	if heading := findFirst(preface, isElement(atom.H1)); heading != nil {
		if text := textOf(heading); text != "" {
			work.Title = text
		}
	}

	for _, rating := range tags["rating"] {
		if mapped, ok := ao3Ratings[strings.ToLower(rating)]; ok {
			work.Rating = mapped
		}
	}

	for _, warning := range tags["archive warning"] {
		if mapped, ok := ao3Warnings[strings.ToLower(warning)]; ok {
			work.Warnings = append(work.Warnings, mapped)
		}
	}

	for _, fandom := range tags["fandom"] {
		work.Fandoms = append(work.Fandoms, engine.Fandom{Name: fandom})
	}

	if languages := tags["language"]; len(languages) > 0 {
		work.Language = languages[0]
	}

	stats := strings.Join(tags["stats"], " ")
	if match := chapterCount.FindStringSubmatch(stats); match != nil {
		work.Complete = match[1] == match[2]
	}

	containers := findAll(root, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && attr(n, "id") == "chapters"
	})
	if len(containers) == 0 {
		if body := findFirst(root, isElement(atom.Body)); body != nil {
			containers = []*xhtml.Node{body}
		}
	}

	for _, container := range containers {
		work.Chapters = append(work.Chapters, ao3Chapters(container)...)
	}
	if len(work.Chapters) == 0 {
		return engine.Work{}, engine.ErrEmpty
	}
	work.IsOneshot = len(work.Chapters) == 1 && work.Complete

	return work, nil
}
