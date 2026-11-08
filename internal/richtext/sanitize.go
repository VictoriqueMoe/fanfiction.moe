package richtext

import (
	"regexp"
	"strings"
	"sync"

	"github.com/microcosm-cc/bluemonday"
)

const (
	maxBytes = 1 << 20
)

var (
	bodyPolicyOnce sync.Once
	bodyPolicy     *bluemonday.Policy
	colourRegex    = regexp.MustCompile(`(?i)^(#[0-9a-f]{3}([0-9a-f]{3})?|rgb\(\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(25[0-5]|2[0-4]\d|1?\d?\d)\s*\))$`)
)

func HTMLPolicy() *bluemonday.Policy {
	bodyPolicyOnce.Do(func() {
		p := bluemonday.UGCPolicy()
		p.AllowAttrs("class").OnElements("p", "span", "blockquote", "code", "pre", "div", "h2", "h3", "ul", "ol", "li", "a")
		p.AllowStyles("text-align").MatchingEnum("left", "center", "right", "justify").OnElements("p", "h2", "h3")
		p.AllowStyles("color").Matching(colourRegex).OnElements("span", "p", "h2", "h3")
		p.RequireNoFollowOnLinks(true)
		p.RequireNoReferrerOnLinks(true)
		p.AddTargetBlankToFullyQualifiedLinks(true)
		bodyPolicy = p
	})
	return bodyPolicy
}

func Clean(raw string) (string, bool) {
	body := strings.TrimSpace(HTMLPolicy().Sanitize(raw))

	return body, len(body) <= maxBytes
}
