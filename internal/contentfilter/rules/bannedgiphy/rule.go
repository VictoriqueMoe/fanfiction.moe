package bannedgiphy

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/giphy"
	"fanfiction.moe/internal/giphy/banlist"
)

type (
	Rule struct {
		banlist banlist.Service
		lookup  giphy.Service
	}
)

func New(b banlist.Service, lookup giphy.Service) *Rule {
	return &Rule{banlist: b, lookup: lookup}
}

func (r *Rule) Name() contentfilter.RuleName {
	return contentfilter.RuleBannedGiphy
}

func (r *Rule) Check(ctx context.Context, texts []string) (*contentfilter.Rejection, error) {
	for _, text := range texts {
		for _, id := range banlist.FindGifIDs(text) {
			if r.banlist.ContainsGif(id) {
				return &contentfilter.Rejection{
					Rule:   contentfilter.RuleBannedGiphy,
					Reason: fmt.Sprintf("This GIF has been banned by a moderator (%s).", id),
					Detail: id,
				}, nil
			}
			if r.lookup != nil {
				if user, ok := r.lookup.UserForGif(ctx, id); ok && r.banlist.ContainsUser(user) {
					return &contentfilter.Rejection{
						Rule:   contentfilter.RuleBannedGiphy,
						Reason: fmt.Sprintf("GIFs from the Giphy channel \"%s\" have been banned by a moderator.", user),
						Detail: user,
					}, nil
				}
			}
		}
		for _, user := range banlist.FindUsers(text) {
			if r.banlist.ContainsUser(user) {
				return &contentfilter.Rejection{
					Rule:   contentfilter.RuleBannedGiphy,
					Reason: fmt.Sprintf("GIFs from the Giphy channel \"%s\" have been banned by a moderator.", user),
					Detail: user,
				}, nil
			}
		}
	}
	return nil, nil
}
