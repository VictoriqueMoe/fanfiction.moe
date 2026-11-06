package og

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/jpeg"
	"strconv"
	"strings"

	"github.com/fogleman/gg"
	"golang.org/x/image/draw"
	"golang.org/x/image/font/sfnt"
)

type (
	storyCard struct {
		Title      string
		Author     string
		Summary    string
		Fandoms    []string
		Rating     string
		Words      int
		Chapters   int
		Complete   bool
		Restricted bool
		Site       string
		Seed       string
	}

	painter struct {
		fonts *fontSet
	}

	textStyle struct {
		typeface *sfnt.Font
		size     float64
		colour   color.Color
	}
)

const (
	CardWidth  = 1200
	CardHeight = 630

	jpegQuality   = 88
	coverX        = 70.0
	coverY        = 58.0
	coverWidth    = 330.0
	coverHeight   = 495.0
	frame         = 14.0
	marginLineX   = 470.0
	textLeft      = 512.0
	textRight     = 1136.0
	ruleStart     = 132.0
	ruleGap       = 44.0
	summaryBottom = 484.0
	baselineLift  = 9.0
	ellipsis      = "…"
	separator     = " · "
	noLineStart   = "、。，．,.!?！？：；」』）】〉》ー"
	hiddenSummary = "The summary and cover are on the story page."
)

var (
	paper      = color.RGBA{R: 0xff, G: 0xfd, B: 0xf9, A: 0xff}
	ink        = color.RGBA{R: 0x20, G: 0x27, B: 0x42, A: 0xff}
	muted      = color.RGBA{R: 0x5f, G: 0x61, B: 0x88, A: 0xff}
	accent     = color.RGBA{R: 0xa3, G: 0x30, B: 0x5a, A: 0xff}
	rule       = color.RGBA{R: 0xdc, G: 0xe9, B: 0xf7, A: 0xff}
	marginRed  = color.RGBA{R: 0xf6, G: 0x9a, B: 0xb6, A: 0xff}
	softShadow = color.RGBA{R: 0xd9, G: 0xbe, B: 0xa2, A: 0xff}
	polaroid   = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	tape       = color.NRGBA{R: 0xc7, G: 0x9c, B: 0xf2, A: 0x8c}
	spine      = color.NRGBA{R: 0x20, G: 0x27, B: 0x42, A: 0x1f}

	bindings = []color.RGBA{
		{R: 0xff, G: 0xde, B: 0xdb, A: 0xff},
		{R: 0xf0, G: 0xdd, B: 0xff, A: 0xff},
		{R: 0xff, G: 0xf3, B: 0xcf, A: 0xff},
		{R: 0xdf, G: 0xf4, B: 0xea, A: 0xff},
		{R: 0xe3, G: 0xf3, B: 0xff, A: 0xff},
		{R: 0xf4, G: 0xdf, B: 0xc1, A: 0xff},
	}

	ratingStamps = map[string]struct {
		label  string
		colour color.RGBA
	}{
		"general":   {label: "General", colour: color.RGBA{R: 0x2e, G: 0x7d, B: 0x5b, A: 0xff}},
		"teen":      {label: "Teen and up", colour: color.RGBA{R: 0x3e, G: 0x5f, B: 0xb8, A: 0xff}},
		"mature":    {label: "Mature", colour: color.RGBA{R: 0x9c, G: 0x54, B: 0x14, A: 0xff}},
		"explicit":  {label: "Explicit", colour: color.RGBA{R: 0xb8, G: 0x32, B: 0x60, A: 0xff}},
		"not_rated": {label: "Not rated", colour: muted},
	}
)

func (p *painter) story(card storyCard, cover image.Image) ([]byte, error) {
	dc := gg.NewContext(CardWidth, CardHeight)
	dc.SetColor(paper)
	dc.Clear()

	dc.SetColor(rule)
	for y := ruleStart; y < CardHeight-24; y += ruleGap {
		dc.DrawRectangle(marginLineX, y, CardWidth-marginLineX, 2)
	}
	dc.Fill()

	dc.SetColor(marginRed)
	dc.DrawRectangle(marginLineX, 0, 3, CardHeight)
	dc.Fill()

	if cover != nil {
		p.photoCover(dc, cover)
	} else if err := p.boundCover(dc, card); err != nil {
		return nil, err
	}

	if err := p.details(dc, card); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dc.Image(), &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode the story card: %w", err)
	}

	return out.Bytes(), nil
}

func (p *painter) photoCover(dc *gg.Context, cover image.Image) {
	dc.SetColor(softShadow)
	dc.DrawRectangle(coverX-frame+6, coverY-frame+10, coverWidth+frame*2, coverHeight+frame*2+26)
	dc.Fill()

	dc.SetColor(polaroid)
	dc.DrawRectangle(coverX-frame, coverY-frame, coverWidth+frame*2, coverHeight+frame*2+26)
	dc.Fill()

	dc.DrawImage(fill(cover, int(coverWidth), int(coverHeight)), int(coverX), int(coverY))

	dc.Push()
	dc.RotateAbout(gg.Radians(-4), coverX+coverWidth/2, coverY-frame)
	dc.SetColor(tape)
	dc.DrawRectangle(coverX+coverWidth/2-70, coverY-frame-16, 140, 34)
	dc.Fill()
	dc.Pop()
}

func (p *painter) boundCover(dc *gg.Context, card storyCard) error {
	dc.SetColor(softShadow)
	dc.DrawRectangle(coverX+8, coverY+10, coverWidth, coverHeight)
	dc.Fill()

	dc.SetColor(binding(card.Seed))
	dc.DrawRectangle(coverX, coverY, coverWidth, coverHeight)
	dc.Fill()

	dc.SetColor(spine)
	dc.DrawRectangle(coverX, coverY, 26, coverHeight)
	dc.Fill()

	dc.SetColor(ink)
	dc.SetLineWidth(2)
	dc.DrawRectangle(coverX+44, coverY+22, coverWidth-66, coverHeight-44)
	dc.Stroke()

	innerLeft := coverX + 64
	innerWidth := coverWidth - 106

	authorStyle := textStyle{typeface: p.fonts.body, size: 24, colour: muted}
	author, err := p.lines(dc, card.Author, authorStyle, innerWidth, 2)
	if err != nil {
		return err
	}

	titleStyle := textStyle{typeface: p.fonts.display, size: 38, colour: ink}
	title, err := p.lines(dc, card.Title, titleStyle, innerWidth, 6)
	if err != nil {
		return err
	}

	block := float64(len(title))*48 + 40 + float64(len(author))*32
	y := coverY + (coverHeight-block)/2 + 34
	centre := innerLeft + innerWidth/2
	for _, line := range title {
		dc.DrawStringAnchored(line, centre, y, 0.5, 0)
		y += 48
	}

	dc.SetLineWidth(2)
	dc.DrawLine(centre-40, y-14, centre+40, y-14)
	dc.Stroke()

	if err := p.use(dc, card.Author, authorStyle); err != nil {
		return err
	}

	y += 26
	for _, line := range author {
		dc.DrawStringAnchored(line, centre, y, 0.5, 0)
		y += 32
	}

	return nil
}

func (p *painter) details(dc *gg.Context, card storyCard) error {
	width := textRight - textLeft
	y := 92.0

	if len(card.Fandoms) > 0 {
		fandoms, err := p.lines(dc, strings.ToUpper(strings.Join(card.Fandoms, separator)), textStyle{typeface: p.fonts.body, size: 22, colour: muted}, width, 1)
		if err != nil {
			return err
		}
		dc.DrawString(fandoms[0], textLeft, y)
	}

	title, err := p.lines(dc, card.Title, textStyle{typeface: p.fonts.display, size: 56, colour: ink}, width, 2)
	if err != nil {
		return err
	}

	y = 168
	for _, line := range title {
		dc.DrawString(line, textLeft, y)
		y += 64
	}

	byline, err := p.lines(dc, "by "+card.Author, textStyle{typeface: p.fonts.body, size: 28, colour: accent}, width, 1)
	if err != nil {
		return err
	}

	y -= 14
	dc.DrawString(byline[0], textLeft, y)

	baseline := ruleStart
	for baseline < y+36 {
		baseline += ruleGap
	}
	baseline -= baselineLift

	if card.Restricted {
		if err := p.use(dc, hiddenSummary, textStyle{typeface: p.fonts.body, size: 24, colour: muted}); err != nil {
			return err
		}
		dc.DrawString(hiddenSummary, textLeft, baseline)

		return p.footer(dc, card)
	}

	if card.Summary == "" {
		return p.footer(dc, card)
	}

	room := int((summaryBottom-baseline)/ruleGap) + 1
	summary, err := p.lines(dc, card.Summary, textStyle{typeface: p.fonts.body, size: 26, colour: ink}, width, room)
	if err != nil {
		return err
	}

	for _, line := range summary {
		dc.DrawString(line, textLeft, baseline)
		baseline += ruleGap
	}

	return p.footer(dc, card)
}

func (p *painter) footer(dc *gg.Context, card storyCard) error {
	stamp, ok := ratingStamps[card.Rating]
	if !ok {
		stamp = ratingStamps["not_rated"]
	}

	label := strings.ToUpper(stamp.label)
	if err := p.use(dc, label, textStyle{typeface: p.fonts.display, size: 26, colour: stamp.colour}); err != nil {
		return err
	}

	stampWidth, _ := dc.MeasureString(label)
	stampWidth += 36

	dc.Push()
	dc.RotateAbout(gg.Radians(-3), textLeft+stampWidth/2, 548)
	dc.SetColor(stamp.colour)
	dc.SetLineWidth(3)
	dc.DrawRoundedRectangle(textLeft, 524, stampWidth, 48, 8)
	dc.Stroke()
	dc.DrawStringAnchored(label, textLeft+stampWidth/2, 548, 0.5, 0.35)
	dc.Pop()

	facts := []string{plural(card.Words, "word", "words"), plural(card.Chapters, "chapter", "chapters")}
	if card.Complete {
		facts = append(facts, "Complete")
	} else {
		facts = append(facts, "In progress")
	}

	summary := strings.Join(facts, separator)
	if err := p.use(dc, summary, textStyle{typeface: p.fonts.body, size: 22, colour: muted}); err != nil {
		return err
	}
	dc.DrawString(summary, textLeft+stampWidth+28, 556)

	if err := p.use(dc, card.Site, textStyle{typeface: p.fonts.display, size: 30, colour: accent}); err != nil {
		return err
	}
	dc.DrawStringAnchored(card.Site, textRight, 604, 1, 0)

	return nil
}

func (p *painter) use(dc *gg.Context, text string, style textStyle) error {
	face, err := p.fonts.face(style.typeface, text+ellipsis, style.size)
	if err != nil {
		return fmt.Errorf("load a font face: %w", err)
	}

	dc.SetFontFace(face)
	dc.SetColor(style.colour)

	return nil
}

func (p *painter) lines(dc *gg.Context, text string, style textStyle, width float64, maxLines int) ([]string, error) {
	if err := p.use(dc, text, style); err != nil {
		return nil, err
	}

	if text == "" {
		return nil, nil
	}

	return clamp(dc, wrap(dc, text, width), width, maxLines), nil
}

func wrap(dc *gg.Context, text string, width float64) []string {
	var words []string
	for word := range strings.FieldsSeq(text) {
		words = append(words, split(dc, word, width)...)
	}

	var lines []string
	current := ""
	for _, word := range words {
		candidate := word
		if current != "" {
			candidate = current + " " + word
		}

		if fits, _ := dc.MeasureString(candidate); fits <= width || current == "" {
			current = candidate
			continue
		}

		lines = append(lines, current)
		current = word
	}

	if current != "" {
		lines = append(lines, current)
	}

	return lines
}

func split(dc *gg.Context, word string, width float64) []string {
	if measured, _ := dc.MeasureString(word); measured <= width {
		return []string{word}
	}

	var pieces []string
	var piece []rune
	for _, r := range word {
		measured, _ := dc.MeasureString(string(append(piece, r)))
		if measured > width && len(piece) > 0 && !strings.ContainsRune(noLineStart, r) {
			pieces = append(pieces, string(piece))
			piece = nil
		}
		piece = append(piece, r)
	}

	return append(pieces, string(piece))
}

func clamp(dc *gg.Context, lines []string, width float64, maxLines int) []string {
	if len(lines) <= maxLines {
		return lines
	}

	last := []rune(lines[maxLines-1])
	for len(last) > 0 {
		if measured, _ := dc.MeasureString(string(last) + ellipsis); measured <= width {
			break
		}
		last = last[:len(last)-1]
	}

	clamped := append([]string{}, lines[:maxLines-1]...)

	return append(clamped, strings.TrimRight(string(last), " ,.;:")+ellipsis)
}

func fill(src image.Image, width, height int) image.Image {
	bounds := src.Bounds()
	scale := max(float64(width)/float64(bounds.Dx()), float64(height)/float64(bounds.Dy()))
	cropWidth := int(float64(width) / scale)
	cropHeight := int(float64(height) / scale)
	cropX := bounds.Min.X + (bounds.Dx()-cropWidth)/2
	cropY := bounds.Min.Y + (bounds.Dy()-cropHeight)/2

	out := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(out, out.Bounds(), src, image.Rect(cropX, cropY, cropX+cropWidth, cropY+cropHeight), draw.Src, nil)

	return out
}

func binding(seed string) color.RGBA {
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))

	return bindings[h.Sum32()%uint32(len(bindings))]
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}

	return groupDigits(n) + " " + many
}

func groupDigits(n int) string {
	digits := strconv.Itoa(n)
	var out strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(r)
	}

	return out.String()
}
