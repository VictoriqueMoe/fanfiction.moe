package engines

import (
	"fmt"
	"html"
	"io"
	"strings"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/export/engine"
	"fanfiction.moe/internal/export/engines/util"
)

const (
	pageStyle = `body{max-width:42em;margin:2em auto;padding:0 1em;font-family:Georgia,serif;line-height:1.7}` +
		`h1,h2{line-height:1.25}dl{display:grid;grid-template-columns:max-content 1fr;gap:.25em 1em}dt{font-weight:bold}dd{margin:0}` +
		`.notice{font-size:.9em;font-style:italic;border-top:1px solid #999;padding-top:1em}.source{font-size:.9em}` +
		`.chapter{margin-top:3em;border-top:1px solid #999;padding-top:1em}`
)

type (
	HTML struct{}
)

func (HTML) Format() engine.Format {
	return engine.FormatHTML
}

func (HTML) ContentType() string {
	return "text/html; charset=utf-8"
}

func (HTML) Extension() string {
	return "html"
}

func (HTML) WriteStory(w io.Writer, story dto.StoryDownload) error {
	var out strings.Builder
	out.WriteString("<!doctype html>\n<html lang=\"" + html.EscapeString(story.Language) + "\">\n<head>\n<meta charset=\"utf-8\">\n")
	out.WriteString("<meta name=\"robots\" content=\"noindex, noai, noimageai\">\n")
	out.WriteString("<title>" + html.EscapeString(story.Title) + "</title>\n<style>" + pageStyle + "</style>\n</head>\n<body>\n")
	out.WriteString(util.TitlePage(story))

	for i, chapter := range story.Chapters {
		out.WriteString("\n<section class=\"chapter\">")
		if heading := util.ChapterHeading(story, i); heading != "" {
			out.WriteString("<h2>" + html.EscapeString(heading) + "</h2>")
		}
		out.WriteString(util.ChapterContent(chapter))
		out.WriteString("</section>")
	}

	out.WriteString("\n</body>\n</html>\n")

	if _, err := io.WriteString(w, out.String()); err != nil {
		return fmt.Errorf("write html: %w", err)
	}

	return nil
}
