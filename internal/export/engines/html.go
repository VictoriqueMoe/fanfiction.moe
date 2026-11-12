package engines

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"regexp"
	"strconv"
	"strings"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/export/engine"
	"fanfiction.moe/internal/export/engines/util"
	"fanfiction.moe/internal/media"
)

const (
	pageStyle = `body{max-width:42em;margin:2em auto;padding:0 1em;font-family:Georgia,serif;line-height:1.7}` +
		`h1,h2{line-height:1.25}dl{display:grid;grid-template-columns:max-content 1fr;gap:.25em 1em}dt{font-weight:bold}dd{margin:0}` +
		`.notice{font-size:.9em;font-style:italic;border-top:1px solid #999;padding-top:1em}.source{font-size:.9em}` +
		`.chapter{margin-top:3em;border-top:1px solid #999;padding-top:1em}` +
		`.pictures{position:absolute}.picture{display:block;max-width:100%;height:auto;margin:1em auto}`
	pictureID = "ffm-picture-"
)

type (
	HTML struct{}

	pictureShape struct {
		width  int
		height int
	}
)

var (
	imgTag   = regexp.MustCompile(`<img [^>]*/>`)
	imgSrc   = regexp.MustCompile(`\bsrc="([^"]*)"`)
	imgAlt   = regexp.MustCompile(`\balt="([^"]*)"`)
	imgWidth = regexp.MustCompile(`\bwidth="(\d+)"`)
	noShape  = pictureShape{}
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

func (HTML) WriteStory(w io.Writer, story dto.StoryDownload, open engine.OpenPicture) error {
	head := "<!doctype html>\n<html lang=\"" + html.EscapeString(story.Language) + "\">\n<head>\n<meta charset=\"utf-8\">\n" +
		"<meta name=\"robots\" content=\"noindex, noai, noimageai\">\n" +
		"<title>" + html.EscapeString(story.Title) + "</title>\n<style>" + pageStyle + "</style>\n</head>\n<body>\n"
	if _, err := io.WriteString(w, head); err != nil {
		return fmt.Errorf("write html: %w", err)
	}

	shapes, sources, err := writePictureShapes(w, story.Pictures, open)
	if err != nil {
		return fmt.Errorf("write html pictures: %w", err)
	}

	if _, err := io.WriteString(w, util.TitlePage(story)); err != nil {
		return fmt.Errorf("write html: %w", err)
	}

	for i, chapter := range story.Chapters {
		var section strings.Builder
		section.WriteString("\n<section class=\"chapter\">")
		if heading := util.ChapterHeading(story, i); heading != "" {
			section.WriteString("<h2>" + html.EscapeString(heading) + "</h2>")
		}
		section.WriteString(util.ChapterContent(chapter, sources))
		section.WriteString("</section>")

		if _, err := io.WriteString(w, usePictureShapes(section.String(), shapes)); err != nil {
			return fmt.Errorf("write html: %w", err)
		}
	}

	if _, err := io.WriteString(w, "\n</body>\n</html>\n"); err != nil {
		return fmt.Errorf("write html: %w", err)
	}

	return nil
}

func writePictureShapes(w io.Writer, pictures []dto.DownloadPicture, open engine.OpenPicture) (map[string]pictureShape, map[string]string, error) {
	shapes := make(map[string]pictureShape, len(pictures))
	sources := make(map[string]string, len(pictures))
	if len(pictures) == 0 {
		return shapes, sources, nil
	}

	if _, err := io.WriteString(w, `<svg class="pictures" width="0" height="0" aria-hidden="true"><defs>`); err != nil {
		return nil, nil, err
	}

	for i, picture := range pictures {
		id := pictureID + strconv.Itoa(i+1)
		shape, err := writePictureShape(w, id, picture, open)
		if err != nil {
			return nil, nil, err
		}

		if shape == noShape {
			sources[picture.Source] = ""
			continue
		}

		shapes["#"+id] = shape
		sources[picture.Source] = "#" + id
	}

	if _, err := io.WriteString(w, `</defs></svg>`); err != nil {
		return nil, nil, err
	}

	return shapes, sources, nil
}

func writePictureShape(w io.Writer, id string, picture dto.DownloadPicture, open engine.OpenPicture) (pictureShape, error) {
	reader, err := open(picture.Source)
	if err != nil {
		return noShape, nil
	}
	defer func() {
		_ = reader.Close()
	}()

	var header bytes.Buffer
	width, height := media.DecodeDimensions(io.TeeReader(reader, &header))
	if width == 0 || height == 0 {
		return noShape, nil
	}

	opening := `<image id="` + id + `" width="` + strconv.Itoa(width) + `" height="` + strconv.Itoa(height) +
		`" href="data:` + html.EscapeString(picture.MediaType) + `;base64,`
	if _, err := io.WriteString(w, opening); err != nil {
		return noShape, err
	}

	encoder := base64.NewEncoder(base64.StdEncoding, w)
	if _, err := encoder.Write(header.Bytes()); err != nil {
		return noShape, err
	}
	if _, err := io.Copy(encoder, reader); err != nil {
		return noShape, err
	}
	if err := encoder.Close(); err != nil {
		return noShape, err
	}

	if _, err := io.WriteString(w, `"/>`); err != nil {
		return noShape, err
	}

	return pictureShape{width: width, height: height}, nil
}

func usePictureShapes(section string, shapes map[string]pictureShape) string {
	if len(shapes) == 0 {
		return section
	}

	return imgTag.ReplaceAllStringFunc(section, func(tag string) string {
		src := imgSrc.FindStringSubmatch(tag)
		if src == nil {
			return tag
		}

		shape, ok := shapes[src[1]]
		if !ok {
			return tag
		}

		label := ""
		if alt := imgAlt.FindStringSubmatch(tag); alt != nil {
			label = alt[1]
		}

		width := strconv.Itoa(shape.width)
		if chosen := imgWidth.FindStringSubmatch(tag); chosen != nil {
			width = chosen[1]
		}

		return `<svg class="picture" viewBox="0 0 ` + strconv.Itoa(shape.width) + ` ` + strconv.Itoa(shape.height) +
			`" width="` + width + `" role="img" aria-label="` + label + `"><use href="` + src[1] + `"/></svg>`
	})
}
