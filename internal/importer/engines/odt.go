package engines

import (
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
	odtDrawNS  = "urn:oasis:names:tc:opendocument:xmlns:drawing:1.0"
	odtSvgNS   = "urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0"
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
	if !util.HasExtension(src.Filename, ".odt") || !util.IsZip(src) {
		return false
	}

	a, err := util.OpenArchive(src)

	return err == nil && a.Has(odtContent) && a.StartsWith(odtMime, odtType)
}

func (o *ODT) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	a, err := util.OpenArchive(src)
	if err != nil {
		return nil, err
	}

	metaTitle := ""
	if a.Has(odtMeta) {
		if err := a.Read(odtMeta, func(r io.Reader) error {
			metaTitle = util.MetadataTitle(r)
			return nil
		}); err != nil {
			return nil, err
		}
	}

	var blocks []util.Block
	if err := a.Read(odtContent, func(r io.Reader) error {
		var parseErr error
		blocks, parseErr = odtBlocks(r)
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

func odtBlocks(content io.Reader) ([]util.Block, error) {
	decoder := xml.NewDecoder(content)

	styles := map[string]odtStyle{}
	var blocks []util.Block
	var body strings.Builder
	var text strings.Builder
	var spans []odtStyle
	styleName := ""
	depth := 0
	level := 0
	frames := 0
	frameIsPicture := false
	inFrameAlt := false
	var frameAlt strings.Builder
	pictures := 0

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
				styleName = util.AttrValue(element, "name")
			case element.Name.Space == odtStyleNS && element.Name.Local == "text-properties" && styleName != "":
				styles[styleName] = odtStyle{
					bold:   util.AttrValue(element, "font-weight") == "bold",
					italic: util.AttrValue(element, "font-style") == "italic",
				}
			case element.Name.Space == odtDrawNS && element.Name.Local == "frame":
				if frames == 0 {
					frameIsPicture = false
					frameAlt.Reset()
				}
				frames++
			case element.Name.Space == odtDrawNS && element.Name.Local == "image" && frames > 0:
				frameIsPicture = true
			case element.Name.Space == odtSvgNS && (element.Name.Local == "title" || element.Name.Local == "desc") && frames > 0:
				inFrameAlt = true
			case element.Name.Space == odtTextNS && (element.Name.Local == "p" || element.Name.Local == "h"):
				if depth == 0 {
					body.Reset()
					text.Reset()
					level = 0
					pictures = 0
					if element.Name.Local == "h" {
						level = 1
						if outline, err := strconv.Atoi(util.AttrValue(element, "outline-level")); err == nil && outline >= 1 && outline <= 6 {
							level = outline
						}
					}
					if util.HeadingFromName(util.AttrValue(element, "style-name")) == util.TitleBlock {
						level = util.TitleBlock
					}
				}
				depth++
			case element.Name.Space == odtTextNS && element.Name.Local == "span":
				spans = append(spans, styles[util.AttrValue(element, "style-name")])
			case element.Name.Space == odtTextNS && element.Name.Local == "line-break":
				body.WriteString("<br>")
			case element.Name.Space == odtTextNS && element.Name.Local == "tab":
				write(" ")
			case element.Name.Space == odtTextNS && element.Name.Local == "s":
				count, err := strconv.Atoi(util.AttrValue(element, "c"))
				if err != nil || count < 1 {
					count = 1
				}
				write(strings.Repeat(" ", min(count, 16)))
			}
		case xml.CharData:
			if inFrameAlt {
				if frameAlt.Len() == 0 {
					frameAlt.Write(element)
				}
				continue
			}
			if depth > 0 {
				write(string(element))
			}
		case xml.EndElement:
			switch {
			case element.Name.Space == odtStyleNS && element.Name.Local == "style":
				styleName = ""
			case element.Name.Space == odtSvgNS && (element.Name.Local == "title" || element.Name.Local == "desc"):
				inFrameAlt = false
			case element.Name.Space == odtDrawNS && element.Name.Local == "frame":
				frames--
				if frames == 0 && frameIsPicture && depth > 0 {
					body.WriteString(util.PictureToUpload(frameAlt.String()))
					pictures++
				}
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
				if plain == "" && pictures == 0 {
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
