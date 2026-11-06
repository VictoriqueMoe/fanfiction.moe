package engines

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines/util"

	"github.com/yuin/goldmark"
)

var (
	utf8BOM = []byte{0xEF, 0xBB, 0xBF}
)

type (
	Text struct{}

	Markdown struct {
		renderer goldmark.Markdown
	}
)

func NewText() *Text {
	return &Text{}
}

func NewMarkdown() *Markdown {
	return &Markdown{renderer: goldmark.New()}
}

func hasExtension(filename string, extensions ...string) bool {
	ext := strings.ToLower(filepath.Ext(filename))

	return slices.Contains(extensions, ext)
}

func (t *Text) Name() string {
	return "text"
}

func (t *Text) Accepts(src engine.Source) bool {
	return hasExtension(src.Filename, ".txt") && utf8.Valid(src.Data)
}

func (t *Text) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	title, chapters := util.SplitDocument("", util.TitleFromFilename(src.Filename), util.TextParagraphs(string(bytes.TrimPrefix(src.Data, utf8BOM))))
	if len(chapters) == 0 {
		return nil, engine.ErrEmpty
	}

	return []engine.Work{{Title: title, Chapters: chapters}}, nil
}

func (m *Markdown) Name() string {
	return "markdown"
}

func (m *Markdown) Accepts(src engine.Source) bool {
	return hasExtension(src.Filename, ".md", ".markdown") && utf8.Valid(src.Data)
}

func (m *Markdown) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	var rendered bytes.Buffer
	if err := m.renderer.Convert(bytes.TrimPrefix(src.Data, utf8BOM), &rendered); err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	body, err := util.BodyOf(rendered.Bytes())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	title, chapters := util.SplitDocument("", util.TitleFromFilename(src.Filename), util.HTMLBlocks(body))
	if len(chapters) == 0 {
		return nil, engine.ErrEmpty
	}

	return []engine.Work{{Title: title, Chapters: chapters}}, nil
}
