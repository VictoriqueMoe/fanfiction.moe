package search

import (
	"fmt"
	"net/url"

	"fanfiction.moe/internal/model"
)

var (
	urlBuilders = map[model.SearchEntityType]func(model.SearchResult) string{
		model.SearchEntityFanfic:    selfURL("/stories/"),
		model.SearchEntityFandom:    selfURL("/categories/"),
		model.SearchEntityUniverse:  selfURL("/universes/"),
		model.SearchEntityCharacter: selfURL("/characters/"),
		model.SearchEntityUser:      profileURL,
		model.SearchEntityTitle:     noURL,

		model.SearchEntityAnnouncement: selfURL("/announcements/"),
	}
)

func noURL(model.SearchResult) string {
	return ""
}

func profileURL(r model.SearchResult) string {
	return "/users/" + url.PathEscape(r.AuthorUsername)
}

func init() {
	for _, t := range AllEntityTypes() {
		if _, ok := urlBuilders[t]; !ok {
			panic(fmt.Sprintf("search.urlBuilders: missing URL builder for entity type %q (listed in search.AllEntityTypes but not in internal/search/urls.go)", t))
		}
	}
}

func selfURL(prefix string) func(model.SearchResult) string {
	return func(r model.SearchResult) string {
		return prefix + r.ID
	}
}

func BuildURL(r model.SearchResult) string {
	if fn, ok := urlBuilders[r.EntityType]; ok {
		return fn(r)
	}
	return ""
}
