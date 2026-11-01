package slurs

import (
	"context"
	"regexp"
	"strings"

	"fanfiction.moe/internal/contentfilter"
)

type (
	Rule struct {
		patterns []*regexp.Regexp
	}
)

const (
	trailingAnchor = `(?:\W|$)`
)

func New() *Rule {
	compiled := make([]*regexp.Regexp, 0, len(rawPatterns))
	for _, p := range rawPatterns {
		compiled = append(compiled, regexp.MustCompile(`(?i)`+p))
	}
	return &Rule{patterns: compiled}
}

func NewStrict() *Rule {
	compiled := make([]*regexp.Regexp, 0, len(rawPatterns))
	for _, p := range rawPatterns {
		compiled = append(compiled, regexp.MustCompile(`(?i)`+strings.TrimSuffix(p, trailingAnchor)))
	}
	return &Rule{patterns: compiled}
}

func (r *Rule) Name() contentfilter.RuleName {
	return contentfilter.RuleSlurs
}

func (r *Rule) Check(_ context.Context, texts []string) (*contentfilter.Rejection, error) {
	for _, text := range texts {
		normalised := contentfilter.Normalise(text)
		for _, pattern := range r.patterns {
			if pattern.MatchString(normalised) {
				return &contentfilter.Rejection{
					Rule:   contentfilter.RuleSlurs,
					Reason: "Your message contains language that is not allowed on this site.",
				}, nil
			}
		}
	}
	return nil, nil
}
