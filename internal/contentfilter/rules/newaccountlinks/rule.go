package newaccountlinks

import (
	"context"
	"regexp"
	"slices"

	"fanfiction.moe/internal/authctx"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/contentfilter"
)

type (
	Rule struct {
		authzSvc authz.Service
	}
)

var (
	linkPattern = regexp.MustCompile(`(?i)\b(?:https?://|www\.)\S+`)
)

func New(authzSvc authz.Service) *Rule {
	return &Rule{authzSvc: authzSvc}
}

func (r *Rule) Name() contentfilter.RuleName {
	return contentfilter.RuleNewAccountLinks
}

func (r *Rule) Check(ctx context.Context, texts []string) (*contentfilter.Rejection, error) {
	if !slices.ContainsFunc(texts, linkPattern.MatchString) {
		return nil, nil
	}

	userID, ok := authctx.UserID(ctx)
	if !ok {
		return nil, nil
	}

	if !r.authzSvc.IsRestrictedNewAccount(ctx, userID) {
		return nil, nil
	}

	return &contentfilter.Rejection{
		Rule:   contentfilter.RuleNewAccountLinks,
		Reason: "New accounts cannot post links. Please try again once your account is a day old.",
	}, nil
}
