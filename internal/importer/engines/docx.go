package engines

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"

	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines/util"
)

const (
	docxDocument = "word/document.xml"
	docxStyles   = "word/styles.xml"
	docxCore     = "docProps/core.xml"
	wordNS       = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
)

type (
	Docx struct{}

	docxRun struct {
		bold      bool
		italic    bool
		underline bool
		strike    bool
		text      strings.Builder
	}
)

func NewDocx() *Docx {
	return &Docx{}
}

func (d *Docx) Name() string {
	return "docx"
}

func (d *Docx) Accepts(src engine.Source) bool {
	if !hasExtension(src.Filename, ".docx") || !util.IsZip(src) {
		return false
	}

	a, err := util.OpenArchive(src)

	return err == nil && a.Has(docxDocument)
}

func (d *Docx) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	a, err := util.OpenArchive(src)
	if err != nil {
		return nil, err
	}

	levels := map[string]int{}
	if a.Has(docxStyles) {
		if err := a.Read(docxStyles, func(r io.Reader) error {
			levels = docxHeadingStyles(r)
			return nil
		}); err != nil {
			return nil, err
		}
	}

	metaTitle := ""
	if a.Has(docxCore) {
		if err := a.Read(docxCore, func(r io.Reader) error {
			metaTitle = coreTitle(r)
			return nil
		}); err != nil {
			return nil, err
		}
	}

	var blocks []util.Block
	if err := a.Read(docxDocument, func(r io.Reader) error {
		var parseErr error
		blocks, parseErr = docxBlocks(r, levels)
		return parseErr
	}); err != nil {
		return nil, err
	}

	title, chapters := util.SplitDocument(metaTitle, util.TitleFromFilename(src.Filename), blocks)
	if len(chapters) == 0 {
		return nil, engine.ErrEmpty
	}

	return []engine.Work{{Title: title, Chapters: chapters}}, nil
}

func attrValue(start xml.StartElement, local string) string {
	for _, a := range start.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}

	return ""
}

func headingFromName(name string) int {
	lowered := strings.ToLower(strings.TrimSpace(name))
	if lowered == "title" {
		return util.TitleBlock
	}

	if rest, ok := strings.CutPrefix(lowered, "heading"); ok {
		level, err := strconv.Atoi(strings.TrimSpace(rest))
		if err == nil && level >= 1 && level <= 6 {
			return level
		}
	}

	return 0
}

func docxHeadingStyles(styles io.Reader) map[string]int {
	levels := map[string]int{}
	decoder := xml.NewDecoder(styles)

	styleID := ""
	for {
		token, err := decoder.Token()
		if err != nil {
			return levels
		}

		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}

		switch start.Name.Local {
		case "style":
			styleID = attrValue(start, "styleId")
			if level := headingFromName(styleID); level != 0 {
				levels[styleID] = level
			}
		case "name":
			if level := headingFromName(attrValue(start, "val")); level != 0 && styleID != "" {
				levels[styleID] = level
			}
		case "outlineLvl":
			level, err := strconv.Atoi(attrValue(start, "val"))
			if err == nil && styleID != "" && level < 6 {
				if _, named := levels[styleID]; !named {
					levels[styleID] = level + 1
				}
			}
		}
	}
}

func coreTitle(core io.Reader) string {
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

func (r *docxRun) html() string {
	text := html.EscapeString(r.text.String())
	if text == "" {
		return ""
	}

	if r.bold {
		text = "<strong>" + text + "</strong>"
	}
	if r.italic {
		text = "<em>" + text + "</em>"
	}
	if r.underline {
		text = "<u>" + text + "</u>"
	}
	if r.strike {
		text = "<s>" + text + "</s>"
	}

	return text
}

func toggledOn(start xml.StartElement) bool {
	value := strings.ToLower(attrValue(start, "val"))

	return value != "false" && value != "0" && value != "none"
}

func docxBlocks(document io.Reader, levels map[string]int) ([]util.Block, error) {
	decoder := xml.NewDecoder(document)

	var blocks []util.Block
	var paragraphHTML strings.Builder
	var paragraphText strings.Builder
	var run *docxRun
	inParagraph := false
	inRunProps := false
	level := 0

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return blocks, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
		}

		switch element := token.(type) {
		case xml.StartElement:
			if element.Name.Space != wordNS {
				continue
			}
			switch element.Name.Local {
			case "p":
				inParagraph = true
				level = 0
				paragraphHTML.Reset()
				paragraphText.Reset()
			case "pStyle":
				level = levels[attrValue(element, "val")]
			case "outlineLvl":
				if outline, err := strconv.Atoi(attrValue(element, "val")); err == nil && outline < 6 && level == 0 {
					level = outline + 1
				}
			case "r":
				run = &docxRun{}
			case "rPr":
				inRunProps = run != nil
			case "b":
				if inRunProps {
					run.bold = toggledOn(element)
				}
			case "i":
				if inRunProps {
					run.italic = toggledOn(element)
				}
			case "u":
				if inRunProps {
					run.underline = toggledOn(element)
				}
			case "strike":
				if inRunProps {
					run.strike = toggledOn(element)
				}
			case "t":
				var text string
				if err := decoder.DecodeElement(&text, &element); err != nil {
					return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
				}
				if run != nil {
					run.text.WriteString(text)
				}
				paragraphText.WriteString(text)
			case "tab":
				if run != nil {
					run.text.WriteString(" ")
				}
			case "br":
				if run != nil && inParagraph {
					paragraphHTML.WriteString(run.html())
					paragraphHTML.WriteString("<br>")
					run = &docxRun{bold: run.bold, italic: run.italic, underline: run.underline, strike: run.strike}
				}
			}
		case xml.EndElement:
			if element.Name.Space != wordNS {
				continue
			}
			switch element.Name.Local {
			case "rPr":
				inRunProps = false
			case "r":
				if run != nil {
					paragraphHTML.WriteString(run.html())
				}
				run = nil
			case "p":
				inParagraph = false
				text := strings.TrimSpace(paragraphText.String())
				if text == "" {
					continue
				}
				if level != 0 {
					blocks = append(blocks, util.HeadingBlock(level, text))
					continue
				}
				blocks = append(blocks, util.Paragraph(paragraphHTML.String()))
			}
		}
	}
}
