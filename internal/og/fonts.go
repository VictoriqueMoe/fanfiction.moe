package og

import (
	"embed"
	"fmt"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

type (
	fontSet struct {
		display *sfnt.Font
		body    *sfnt.Font
		cjk     *sfnt.Font
	}
)

var (
	//go:embed fonts/*.ttf
	fontFiles embed.FS
)

func loadFonts() (*fontSet, error) {
	display, err := parseFont("fonts/ShortStack-Regular.ttf")
	if err != nil {
		return nil, err
	}

	body, err := parseFont("fonts/Literata.ttf")
	if err != nil {
		return nil, err
	}

	cjk, err := parseFont("fonts/Yomogi-Regular.ttf")
	if err != nil {
		return nil, err
	}

	return &fontSet{display: display, body: body, cjk: cjk}, nil
}

func parseFont(name string) (*sfnt.Font, error) {
	data, err := fontFiles.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}

	parsed, err := opentype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}

	return parsed, nil
}

func (f *fontSet) face(primary *sfnt.Font, text string, size float64) (font.Face, error) {
	chosen := primary
	for _, candidate := range []*sfnt.Font{primary, f.body, f.cjk} {
		if covers(candidate, text) {
			chosen = candidate
			break
		}
	}

	return opentype.NewFace(chosen, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}

func covers(typeface *sfnt.Font, text string) bool {
	var buf sfnt.Buffer
	for _, r := range text {
		if unicode.IsSpace(r) {
			continue
		}

		index, err := typeface.GlyphIndex(&buf, r)
		if err != nil || index == 0 {
			return false
		}
	}

	return true
}
