package engines

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"

	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines/util"
	"fanfiction.moe/internal/model"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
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

func looksLikeAO3(document io.Reader) bool {
	return util.ContainsAll(document, []byte(`id="preface"`), []byte(`class="tags"`))
}

func (a *AO3HTML) Name() string {
	return "ao3-html"
}

func (a *AO3HTML) Accepts(src engine.Source) bool {
	return util.HasExtension(src.Filename, ".html", ".htm") && looksLikeAO3(io.NewSectionReader(src.Content, 0, src.Size))
}

func (a *AO3HTML) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	root, err := xhtml.Parse(util.SkipBOM(io.NewSectionReader(src.Content, 0, src.Size)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	work, err := readAO3(root, util.TitleFromFilename(src.Filename))
	if err != nil {
		return nil, err
	}

	return []engine.Work{work}, nil
}

func ao3Tags(preface *xhtml.Node) map[string][]string {
	tags := map[string][]string{}

	list := util.FindFirst(preface, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && n.DataAtom == atom.Dl && util.HasClass(n, "tags")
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
			key = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(util.TextOf(child)), ":"))
		case atom.Dd:
			links := util.FindAll(child, util.IsElement(atom.A))
			if len(links) > 0 {
				for _, link := range links {
					if value := util.TextOf(link); value != "" {
						tags[key] = append(tags[key], value)
					}
				}
				continue
			}
			for part := range strings.SplitSeq(util.TextOf(child), ",") {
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
	for _, p := range util.FindAll(preface, util.IsElement(atom.P)) {
		if !strings.EqualFold(util.TextOf(p), label) {
			continue
		}
		for next := p.NextSibling; next != nil; next = next.NextSibling {
			if next.Type != xhtml.ElementNode {
				continue
			}
			if next.DataAtom == atom.Blockquote {
				found = util.InnerHTML(next)
			}
			break
		}
		if found != "" {
			return found
		}
	}

	return ""
}

func ao3Characters(tags map[string][]string) ([]engine.Character, []engine.Pairing) {
	var characters []engine.Character
	var pairings []engine.Pairing
	seen := map[string]bool{}

	add := func(name string) string {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if name != "" && !seen[key] {
			seen[key] = true
			characters = append(characters, engine.Character{Name: name})
		}

		return name
	}

	for _, relationship := range tags["relationship"] {
		kind, joiner := model.PairingPlatonic, "&"
		if strings.Contains(relationship, "/") {
			kind, joiner = model.PairingRomantic, "/"
		}

		var names []string
		for name := range strings.SplitSeq(relationship, joiner) {
			if name = add(name); name != "" {
				names = append(names, name)
			}
		}

		if len(names) > 1 {
			pairings = append(pairings, engine.Pairing{Kind: kind, Names: names})
		}
	}

	for _, name := range tags["character"] {
		add(name)
	}

	return characters, pairings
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
	notesBefore := ""
	sawHeading := false

	for child := container.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xhtml.ElementNode {
			continue
		}

		if util.HasClass(child, "meta") {
			if heading := util.FindFirst(child, func(n *xhtml.Node) bool {
				return n.Type == xhtml.ElementNode && util.HeadingLevel(n.DataAtom) > 0
			}); heading != nil {
				title = ao3ChapterTitle(util.TextOf(heading))
				notesBefore = util.StripTags(ao3Labelled(child, "Chapter Notes"))
				sawHeading = true
			}

			if notesAfter := ao3Labelled(child, "Chapter End Notes"); notesAfter != "" && len(chapters) > 0 {
				chapters[len(chapters)-1].NotesAfter = util.StripTags(notesAfter)
			}
			continue
		}

		if child.DataAtom == atom.Div && util.HasClass(child, "userstuff") {
			chapters = append(chapters, engine.Chapter{Title: title, Body: util.InnerHTML(child), NotesBefore: notesBefore})
			title = ""
			notesBefore = ""
		}
	}

	if !sawHeading && len(chapters) == 0 {
		if body := util.InnerHTML(container); strings.TrimSpace(util.StripTags(body)) != "" {
			chapters = append(chapters, engine.Chapter{Body: body})
		}
	}

	return chapters
}

func readAO3(root *xhtml.Node, fallbackTitle string) (engine.Work, error) {
	preface := util.FindFirst(root, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && util.Attr(n, "id") == "preface"
	})
	if preface == nil {
		preface = root
	}

	tags := ao3Tags(preface)
	characters, pairings := ao3Characters(tags)

	work := engine.Work{
		Title:      fallbackTitle,
		Summary:    util.StripTags(ao3Labelled(preface, "Summary")),
		Notes:      util.StripTags(ao3Labelled(preface, "Notes")),
		Tags:       tags["additional tags"],
		Characters: characters,
		Pairings:   pairings,
	}

	if heading := util.FindFirst(preface, util.IsElement(atom.H1)); heading != nil {
		if text := util.TextOf(heading); text != "" {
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

	containers := util.FindAll(root, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && util.Attr(n, "id") == "chapters"
	})
	if len(containers) == 0 {
		if body := util.FindFirst(root, util.IsElement(atom.Body)); body != nil {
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
