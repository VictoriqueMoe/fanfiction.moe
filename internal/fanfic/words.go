package fanfic

import (
	"html"
	"regexp"
	"unicode"
)

var (
	htmlTagRe = regexp.MustCompile(`<[^>]*>`)
)

func countWords(body string) int {
	plain := html.UnescapeString(htmlTagRe.ReplaceAllString(body, " "))

	count := 0
	inWord := false
	for _, r := range plain {
		switch {
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana):
			count++
			inWord = false
		case unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.Mn, r):
			if !inWord {
				count++
			}
			inWord = true
		case inWord && (r == '\'' || r == '’' || r == '-'):
		default:
			inWord = false
		}
	}

	return count
}
