package engines

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"slices"
	"strconv"
	"strings"

	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines/util"
)

const (
	odtContent = "content.xml"
	odtMeta    = "meta.xml"
	odtMime    = "mimetype"
	odtType    = "application/vnd.oasis.opendocument.text"
	odtTextNS  = "urn:oasis:names:tc:opendocument:xmlns:text:1.0"
	odtStyleNS = "urn:oasis:names:tc:opendocument:xmlns:style:1.0"
)

type (
	ODT struct{}

	odtStyle struct {
		bold   bool
		italic bool
	}
)

func NewODT() *ODT {
	return &ODT{}
}

func (o *ODT) Name() string {
	return "odt"
}

func (o *ODT) Accepts(src engine.Source) bool {
	if !hasExtension(src.Filename, ".odt") || !util.IsZip(src.Data) {
		return false
	}

	a, err := util.OpenArchive(src.Data)
	if err != nil || !a.Has(odtContent) {
		return false
	}

	mime, err := a.ReadFile(odtMime)

	return err == nil && strings.TrimSpace(string(mime)) == odtType
}

func (o *ODT) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	a, err := util.OpenArchive(src.Data)
	if err != nil {
		return nil, err
	}

	content, err := a.ReadFile(odtContent)
	if err != nil {
		return nil, err
	}

	metaTitle := ""
	if a.Has(odtMeta) {
		meta, err := a.ReadFile(odtMeta)
		if err != nil {
			return nil, err
		}
		metaTitle = coreTitle(meta)
	}

	blocks, err := odtBlocks(content)
	if err != nil {
		return nil, err
	}

	title, chapters := util.SplitDocument(metaTitle, util.TitleFromFilename(src.Filename), blocks)
	if len(chapters) == 0 {
		return nil, engine.ErrEmpty
	}

	return []engine.Work{{Title: title, Chapters: chapters}}, nil
}

func odtBlocks(data []byte) ([]util.Block, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))

	styles := map[string]odtStyle{}
	var blocks []util.Block
	var body strings.Builder
	var text strings.Builder
	var spans []odtStyle
	styleName := ""
	depth := 0
	level := 0

	write := func(raw string) {
		escaped := html.EscapeString(raw)
		for _, span := range slices.Backward(spans) {
			if span.bold {
				escaped = "<strong>" + escaped + "</strong>"
			}
			if span.italic {
				escaped = "<em>" + escaped + "</em>"
			}
		}
		body.WriteString(escaped)
		text.WriteString(raw)
	}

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
			switch {
			case element.Name.Space == odtStyleNS && element.Name.Local == "style":
				styleName = attrValue(element, "name")
			case element.Name.Space == odtStyleNS && element.Name.Local == "text-properties" && styleName != "":
				styles[styleName] = odtStyle{
					bold:   attrValue(element, "font-weight") == "bold",
					italic: attrValue(element, "font-style") == "italic",
				}
			case element.Name.Space == odtTextNS && (element.Name.Local == "p" || element.Name.Local == "h"):
				if depth == 0 {
					body.Reset()
					text.Reset()
					level = 0
					if element.Name.Local == "h" {
						level = 1
						if outline, err := strconv.Atoi(attrValue(element, "outline-level")); err == nil && outline >= 1 && outline <= 6 {
							level = outline
						}
					}
					if headingFromName(attrValue(element, "style-name")) == util.TitleBlock {
						level = util.TitleBlock
					}
				}
				depth++
			case element.Name.Space == odtTextNS && element.Name.Local == "span":
				spans = append(spans, styles[attrValue(element, "style-name")])
			case element.Name.Space == odtTextNS && element.Name.Local == "line-break":
				body.WriteString("<br>")
			case element.Name.Space == odtTextNS && element.Name.Local == "tab":
				write(" ")
			case element.Name.Space == odtTextNS && element.Name.Local == "s":
				count, err := strconv.Atoi(attrValue(element, "c"))
				if err != nil || count < 1 {
					count = 1
				}
				write(strings.Repeat(" ", min(count, 16)))
			}
		case xml.CharData:
			if depth > 0 {
				write(string(element))
			}
		case xml.EndElement:
			switch {
			case element.Name.Space == odtStyleNS && element.Name.Local == "style":
				styleName = ""
			case element.Name.Space == odtTextNS && element.Name.Local == "span":
				if len(spans) > 0 {
					spans = spans[:len(spans)-1]
				}
			case element.Name.Space == odtTextNS && (element.Name.Local == "p" || element.Name.Local == "h"):
				depth--
				if depth > 0 {
					continue
				}
				plain := strings.TrimSpace(text.String())
				if plain == "" {
					continue
				}
				if level != 0 {
					blocks = append(blocks, util.HeadingBlock(level, plain))
					continue
				}
				blocks = append(blocks, util.Paragraph(body.String()))
			}
		}
	}
}
