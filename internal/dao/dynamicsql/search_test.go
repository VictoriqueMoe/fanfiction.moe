package dynamicsql

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrefixQuery(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  string
	}{
		{name: "one word being typed", query: "victo", want: "'victo':*"},
		{name: "whole words then the word being typed", query: "kazuya kuj", want: "'kazuya' & 'kuj':*"},
		{name: "punctuation splits words and never reaches the query", query: `o'brien \ a:b|c`, want: "'o' & 'brien' & 'a' & 'b' & 'c':*"},
		{name: "quotes from a phrase search are dropped", query: `"kazuya kuj`, want: "'kazuya' & 'kuj':*"},
		{name: "words in any script", query: "図書", want: "'図書':*"},
		{name: "combining marks stay inside the word", query: "नमस्ते", want: "'नमस्ते':*"},
		{name: "an excluded word is left out", query: "kazuya -grevil kuj", want: "'kazuya' & 'kuj':*"},
		{name: "an excluded last word gives no prefix", query: "kazuya -kuj", want: ""},
		{name: "punctuation alone gives no prefix", query: "!!!", want: ""},
		{name: "blank gives no prefix", query: "   ", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := prefixQuery(tt.query)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}
