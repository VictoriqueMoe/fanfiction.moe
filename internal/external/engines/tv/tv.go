package tv

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	Engine struct {
		*tvmaze
	}
)

const (
	tvMediaType      = "tv"
	animeGenre       = "Anime"
	animationType    = "Animation"
	scriptedType     = "Scripted"
	japaneseLanguage = "Japanese"
	statusRunning    = "Running"
	statusUpcoming   = "In Development"
)

func New() *Engine {
	return &Engine{tvmaze: newTvmaze(tvmazeGap)}
}

func (e *Engine) MediaType() string {
	return tvMediaType
}

func (e *Engine) List(ctx context.Context) ([]spec.ExternalListing, error) {
	var listings []spec.ExternalListing
	for page := 0; ; page++ {
		shows, found, err := e.page(ctx, page)
		if err != nil {
			return nil, err
		}
		if !found {
			return listings, nil
		}

		for _, show := range shows {
			if listing, ok := show.listing(); ok && show.isFandom() {
				listings = append(listings, listing)
			}
		}
	}
}

func (e *Engine) Fetch(ctx context.Context, _ model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	entries := make([]spec.ExternalEntry, 0, len(ids))
	for _, id := range ids {
		if !numericID.MatchString(id) {
			continue
		}

		show, err := e.show(ctx, id)
		if err != nil {
			return nil, err
		}
		if show == nil {
			continue
		}

		listing, ok := show.listing()
		if !ok {
			continue
		}

		entries = append(entries, spec.ExternalEntry{ExternalListing: listing, Synonyms: show.synonyms(listing.Title), Characters: show.characters()})
	}

	return entries, nil
}

func (s tvmazeShow) isFandom() bool {
	return (s.Type == scriptedType || s.Type == animationType) && !s.isAnime()
}

func (s tvmazeShow) isAnime() bool {
	return slices.Contains(s.Genres, animeGenre) || (s.Type == animationType && s.Language == japaneseLanguage)
}

func (s tvmazeShow) listing() (spec.ExternalListing, bool) {
	title := strings.TrimSpace(s.Name)
	if s.ID <= 0 || title == "" {
		return spec.ExternalListing{}, false
	}

	return spec.ExternalListing{
		Kind:       model.ExternalKindTV,
		ExternalID: strconv.Itoa(s.ID),
		Title:      title,
		Popularity: s.Weight,
		StartYear:  yearOf(s.Premiered),
		Airing:     s.Status == statusRunning || s.Status == statusUpcoming,
	}, true
}

func (s tvmazeShow) synonyms(title string) []string {
	seen := map[string]bool{strings.ToLower(title): true}

	names := make([]string, 0, len(s.Embedded.Akas))
	for _, aka := range s.Embedded.Akas {
		name := strings.TrimSpace(aka.Name)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			continue
		}

		seen[key] = true
		names = append(names, name)
	}

	return names
}

func (s tvmazeShow) characters() []spec.ExternalCharacter {
	seen := map[int]bool{}

	cast := make([]spec.ExternalCharacter, 0, len(s.Embedded.Cast))
	for _, credit := range s.Embedded.Cast {
		name := strings.TrimSpace(credit.Character.Name)
		if credit.Self || name == "" || seen[credit.Character.ID] {
			continue
		}

		seen[credit.Character.ID] = true
		cast = append(cast, spec.ExternalCharacter{Source: tvmazeSource, SourceID: strconv.Itoa(credit.Character.ID), Name: name, Aliases: []string{}})
	}

	return cast
}

func yearOf(date string) int {
	year, _, _ := strings.Cut(date, "-")

	number, err := strconv.Atoi(year)
	if err != nil {
		return 0
	}

	return number
}
