package engines

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines/util"

	"github.com/yuin/goldmark"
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

func storyText(src engine.Source) ([]byte, error) {
	text, err := io.ReadAll(util.SkipBOM(io.NewSectionReader(src.Content, 0, src.Size)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	if !utf8.Valid(text) {
		return nil, fmt.Errorf("%w: the file is not UTF-8 text", engine.ErrUnreadable)
	}

	return text, nil
}

func (t *Text) Accepts(src engine.Source) bool {
	return hasExtension(src.Filename, ".txt")
}

func (t *Text) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	text, err := storyText(src)
	if err != nil {
		return nil, err
	}

	title, chapters := util.SplitDocument("", util.TitleFromFilename(src.Filename), util.TextParagraphs(string(text)))
	if len(chapters) == 0 {
		return nil, engine.ErrEmpty
	}

	return []engine.Work{{Title: title, Chapters: chapters}}, nil
}

func (m *Markdown) Name() string {
	return "markdown"
}

func (m *Markdown) Accepts(src engine.Source) bool {
	return hasExtension(src.Filename, ".md", ".markdown")
}

func (m *Markdown) Read(_ context.Context, src engine.Source) ([]engine.Work, error) {
	text, err := storyText(src)
	if err != nil {
		return nil, err
	}

	var rendered bytes.Buffer
	if err := m.renderer.Convert(text, &rendered); err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	body, err := util.BodyOf(&rendered)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	title, chapters := util.SplitDocument("", util.TitleFromFilename(src.Filename), util.HTMLBlocks(body))
	if len(chapters) == 0 {
		return nil, engine.ErrEmpty
	}

	return []engine.Work{{Title: title, Chapters: chapters}}, nil
}
