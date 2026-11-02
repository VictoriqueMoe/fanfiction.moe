package reserved

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsPathSegment(t *testing.T) {
	tests := []struct {
		name    string
		segment string
		want    bool
	}{
		{name: "the stories route", segment: "stories", want: true},
		{name: "the browse route", segment: "browse", want: true},
		{name: "the profile prefix", segment: "user", want: true},
		{name: "a go wildcard mount", segment: "uploads", want: true},
		{name: "the about page", segment: "about", want: true},
		{name: "a hyphenated route", segment: "content-policy", want: true},
		{name: "casing is folded", segment: "Stories", want: true},
		{name: "shouty casing is folded", segment: "UNIVERSES", want: true},
		{name: "an ordinary username is free", segment: "Victorique", want: false},
		{name: "a name merely containing a route word is free", segment: "storiesbykujou", want: false},
		{name: "another substring near-miss is free", segment: "searchlight", want: false},
		{name: "empty is not reserved", segment: "", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given a candidate first path segment

			// when it is checked against the reserved set
			got := IsPathSegment(tc.segment)

			// then only exact, case-folded route names are refused
			assert.Equal(t, tc.want, got)
		})
	}
}
