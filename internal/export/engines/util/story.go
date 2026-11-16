package util

import (
	"bytes"
	"html"
	"strconv"
	"strings"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/richtext"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	TrainingNotice = "This story was downloaded for personal reading. Its author has not agreed to it being used to train AI or machine-learning systems, and it may not be shared, sold or reposted."
)

var (
	ratingLabels = map[string]string{
		"general":   "General audiences",
		"teen":      "Teen and up",
		"mature":    "Mature",
		"explicit":  "Explicit",
		"not_rated": "Not rated",
	}

	warningLabels = map[string]string{
		"none_apply":            "No archive warnings apply",
		"choose_not_to_use":     "Author chose not to use archive warnings",
		"graphic_violence":      "Graphic depictions of violence",
		"major_character_death": "Major character death",
		"non_con":               "Rape or non-consent",
		"underage":              "Underage",
	}
)

func labelled(values []string, labels map[string]string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if label, ok := labels[value]; ok {
			out = append(out, label)
			continue
		}
		out = append(out, value)
	}

	return out
}

func ChapterHeading(story dto.StoryDownload, index int) string {
	chapter := story.Chapters[index]
	if len(story.Chapters) == 1 {
		return chapter.Title
	}

	label := "Chapter " + strconv.Itoa(index+1)
	if strings.TrimSpace(chapter.Title) == "" {
		return label
	}

	return label + ": " + chapter.Title
}

func XHTMLBody(fragment string, pictures map[string]string) string {
	context := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := xhtml.ParseFragment(strings.NewReader(fragment), context)
	if err != nil {
		return "<p>" + html.EscapeString(fragment) + "</p>"
	}

	var out bytes.Buffer
	for _, node := range nodes {
		if !keepPicture(node, pictures) {
			continue
		}

		pointPictures(node, pictures)

		if err := xhtml.Render(&out, node); err != nil {
			return "<p>" + html.EscapeString(fragment) + "</p>"
		}
	}

	return out.String()
}

func keepPicture(node *xhtml.Node, pictures map[string]string) bool {
	if node.Type != xhtml.ElementNode || node.DataAtom != atom.Img {
		return true
	}

	for _, attr := range node.Attr {
		if attr.Key == richtext.WaitingPictureAttr {
			return false
		}

		if replacement, ok := pictures[attr.Val]; ok && attr.Key == "src" && replacement == "" {
			return false
		}
	}

	return true
}

func pointPictures(node *xhtml.Node, pictures map[string]string) {
	if node.Type == xhtml.ElementNode && node.DataAtom == atom.Img {
		for i, attr := range node.Attr {
			if replacement, ok := pictures[attr.Val]; ok && attr.Key == "src" {
				node.Attr[i].Val = replacement
			}
		}
	}

	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		if keepPicture(child, pictures) {
			pointPictures(child, pictures)
		} else {
			node.RemoveChild(child)
		}
		child = next
	}
}

func metaRows(story dto.StoryDownload) [][2]string {
	rows := [][2]string{
		{"Rating", ratingLabels[story.Rating]},
		{"Warnings", strings.Join(labelled(story.Warnings, warningLabels), ", ")},
		{"Fandoms", strings.Join(story.Fandoms, ", ")},
		{"Characters", strings.Join(story.Characters, ", ")},
		{"Genres", strings.Join(story.Genres, ", ")},
		{"Tags", strings.Join(story.Tags, ", ")},
		{"Words", strconv.Itoa(story.Words)},
	}

	kept := rows[:0]
	for _, row := range rows {
		if strings.TrimSpace(row[1]) != "" {
			kept = append(kept, row)
		}
	}

	return kept
}

func plainParagraph(text string) string {
	return strings.ReplaceAll(html.EscapeString(text), "\n", "<br/>")
}

func ChapterContent(chapter dto.DownloadChapter, pictures map[string]string) string {
	var out strings.Builder
	if chapter.NotesBefore != "" {
		out.WriteString(`<div class="notes"><h3>Notes</h3><p>` + plainParagraph(chapter.NotesBefore) + "</p></div>")
	}
	out.WriteString(XHTMLBody(chapter.Body, pictures))
	if chapter.NotesAfter != "" {
		out.WriteString(`<div class="notes"><h3>End notes</h3><p>` + plainParagraph(chapter.NotesAfter) + "</p></div>")
	}

	return out.String()
}

func TitlePage(story dto.StoryDownload) string {
	var out strings.Builder
	out.WriteString("<h1>" + html.EscapeString(story.Title) + "</h1>")
	out.WriteString(`<p class="byline">by ` + html.EscapeString(story.Author) + "</p>")
	out.WriteString("<dl>")
	for _, row := range metaRows(story) {
		out.WriteString("<dt>" + html.EscapeString(row[0]) + "</dt><dd>" + html.EscapeString(row[1]) + "</dd>")
	}
	out.WriteString("</dl>")
	if story.Summary != "" {
		out.WriteString("<h2>Summary</h2><p>" + plainParagraph(story.Summary) + "</p>")
	}
	if story.Notes != "" {
		out.WriteString("<h2>Notes</h2><p>" + plainParagraph(story.Notes) + "</p>")
	}
	out.WriteString(`<p class="notice">` + html.EscapeString(TrainingNotice) + "</p>")
	out.WriteString(`<p class="source">` + html.EscapeString(story.SiteName) + ": " + html.EscapeString(story.URL) + "</p>")

	return out.String()
}
