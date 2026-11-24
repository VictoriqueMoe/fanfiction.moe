package mention

import (
	"regexp"

	"fanfiction.moe/internal/reserved"
	"fanfiction.moe/internal/richtext"
)

const (
	MaxMatches = 20
)

var Pattern = regexp.MustCompile(`\B@(` + reserved.UsernameSource + `)`)

func Usernames(body string) []string {
	matches := Pattern.FindAllStringSubmatch(richtext.PlainText(body), MaxMatches)
	if len(matches) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if _, dup := seen[m[1]]; dup {
			continue
		}

		seen[m[1]] = struct{}{}
		out = append(out, m[1])
	}

	return out
}
