package contentfilter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalise_StripsFormatChars(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"soft hyphen", "hel\U000000ADlo", "hello"},
		{"zero-width space", "f\U0000200Buck", "fuck"},
		{"zwnj and zwj", "a\U0000200Cb\U0000200Dc", "abc"},
		{"bom", "\U0000FEFFleading", "leading"},
		{"word joiner", "trail\U00002060ing", "trailing"},
		{"plain ascii unchanged", "plain", "plain"},
		{"empty", "", ""},
		{"fullwidth letters folded", "ｆｕｃk", "fuck"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got := Normalise(tc.in)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNormaliseLiteral_StripsWhitespace(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"spaced letters", "f u c k", "fuck"},
		{"tab and newline", "f\tu\nc k", "fuck"},
		{"leading and trailing spaces", "  hello  world ", "helloworld"},
		{"mixed invisible and spaces", "f\U000000ADu c\U0000200Bk", "fuck"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got := NormaliseLiteral(tc.in)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}
