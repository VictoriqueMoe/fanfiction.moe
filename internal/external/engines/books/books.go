package books

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	Engine struct {
		*wikidata
	}
)

const (
	booksMediaType  = "books"
	gatewayRetries  = 2
	literaryWork    = "wd:Q7725634"
	novelForms      = "wd:Q8261 wd:Q149537"
	seriesClasses   = "wd:Q277759 wd:Q1667921 wd:Q13593966 wd:Q47068459 wd:Q2005755 wd:Q17710980 wd:Q17710986 wd:Q52269333 wd:Q106974458 wd:Q53843792"
	excludedClasses = "wd:Q20655472 wd:Q21198342 wd:Q104213567 wd:Q14406742"

	novelsQuery = `SELECT ?item ?links ?english ?default WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?form { ` + novelForms + ` }
  ?item wdt:P7937 ?form .
  FILTER(STRENDS(STR(?item), "%d"))
  ?item wdt:P31 ` + literaryWork + ` .
  ?item wikibase:sitelinks ?links .
  FILTER(?links > 0)
  OPTIONAL { ?item rdfs:label ?english . FILTER(LANG(?english) = "en") }
  OPTIONAL { ?item rdfs:label ?default . FILTER(LANG(?default) = "mul") }
}`
	seriesQuery = `SELECT DISTINCT ?item ?links ?english ?default WHERE {
  VALUES ?form { ` + novelForms + ` }
  VALUES ?class { ` + seriesClasses + ` }
  ?part wdt:P31 ` + literaryWork + ` ; wdt:P7937 ?form ; wdt:P179 ?item .
  ?item wdt:P31 ?class ; wikibase:sitelinks ?links .
  FILTER(?links > 0)
  FILTER NOT EXISTS { VALUES ?excluded { ` + excludedClasses + ` } ?item wdt:P31 ?excluded . }
  OPTIONAL { ?item rdfs:label ?english . FILTER(LANG(?english) = "en") }
  OPTIONAL { ?item rdfs:label ?default . FILTER(LANG(?default) = "mul") }
}`
	titlesQuery = `SELECT ?item ?links (MIN(YEAR(?date)) AS ?start) WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  ?item wikibase:sitelinks ?links .
  OPTIONAL { { ?item wdt:P577 ?date } UNION { ?part wdt:P179 ?item . ?part wdt:P577 ?date } }
}
GROUP BY ?item ?links`
	relationsQuery = `SELECT DISTINCT ?item ?other ?up ?links WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  { ?item wdt:P179 ?other . BIND(true AS ?up) } UNION { ?other wdt:P179 ?item . BIND(false AS ?up) }
  ?other wdt:P31 ?type ; wikibase:sitelinks ?links .
  VALUES ?type { ` + literaryWork + ` ` + seriesClasses + ` }
  FILTER(?type != ` + literaryWork + ` || EXISTS { VALUES ?form { ` + novelForms + ` } ?other wdt:P7937 ?form })
  FILTER NOT EXISTS { VALUES ?excluded { ` + excludedClasses + ` } ?other wdt:P31 ?excluded . }
}`
)

func New() *Engine {
	return &Engine{wikidata: newWikidata()}
}

func (b *Engine) MediaType() string {
	return booksMediaType
}

func (b *Engine) List(ctx context.Context) ([]spec.ExternalListing, error) {
	var novels []sparqlRow
	for digit := range 10 {
		part, err := b.listPart(ctx, "novels", fmt.Sprintf(novelsQuery, digit))
		if err != nil {
			return nil, err
		}
		novels = append(novels, part...)
	}

	series, err := b.listPart(ctx, "series", seriesQuery)
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var listings []spec.ExternalListing
	var untitled []sparqlRow
	for _, row := range slices.Concat(novels, series) {
		id := entityID(row.Item.Value)
		if seen[id] || !wikidataID.MatchString(id) {
			continue
		}
		seen[id] = true

		labels := map[string]string{}
		for language, label := range map[string]string{englishLanguage: row.English.Value, defaultLanguage: row.Default.Value} {
			if label = clean(label); label != "" {
				labels[language] = label
			}
		}

		listing, ok := bookListing(model.ExternalKindBook, id, number(row.Links.Value), &itemNames{labels: labels})
		if !ok {
			untitled = append(untitled, row)
			continue
		}

		listings = append(listings, listing)
	}

	if len(untitled) == 0 {
		return listings, nil
	}

	ids := make([]string, 0, len(untitled))
	for _, row := range untitled {
		ids = append(ids, entityID(row.Item.Value))
	}

	names, err := patiently(ctx, b.gatewayPause, func() (map[string]*itemNames, error) {
		return b.names(ctx, ids)
	})
	if gatewayFailed(err) {
		logger.Ctx(ctx).Warn().Err(err).Int("titles", len(ids)).Msg("left out the books without an English title because wikidata kept failing")

		return listings, nil
	}
	if err != nil {
		return nil, err
	}

	for _, row := range untitled {
		id := entityID(row.Item.Value)
		if listing, ok := bookListing(model.ExternalKindBook, id, number(row.Links.Value), names[id]); ok {
			listings = append(listings, listing)
		}
	}

	return listings, nil
}

func (b *Engine) listPart(ctx context.Context, name, query string) ([]sparqlRow, error) {
	rows, err := patiently(ctx, b.gatewayPause, func() ([]sparqlRow, error) {
		return b.rows(ctx, name, query)
	})
	if gatewayFailed(err) {
		logger.Ctx(ctx).Warn().Err(err).Str("part", name).Msg("skipped part of the book list because wikidata kept failing")

		return nil, nil
	}

	return rows, err
}

func patiently[T any](ctx context.Context, gatewayPause time.Duration, query func() (T, error)) (T, error) {
	retries := 0
	for {
		answer, err := query()
		if _, limited := errors.AsType[*engine.RateLimitedError](err); limited {
			continue
		}

		if !gatewayFailed(err) || retries == gatewayRetries {
			return answer, err
		}
		retries++

		select {
		case <-time.After(gatewayPause):
		case <-ctx.Done():
			return answer, ctx.Err()
		}
	}
}

func (b *Engine) Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	items := validIDs(ids)
	if len(items) == 0 {
		return nil, nil
	}

	titles, err := b.rows(ctx, "titles", fmt.Sprintf(titlesQuery, values(items)))
	if err != nil {
		return nil, err
	}

	relations, err := b.rows(ctx, "relations", fmt.Sprintf(relationsQuery, values(items)))
	if err != nil {
		return nil, err
	}

	cast, err := b.castOf(ctx, items)
	if err != nil {
		return nil, err
	}

	wanted := map[string]bool{}
	for _, id := range items {
		wanted[id] = true
	}
	for _, row := range relations {
		wanted[entityID(row.Other.Value)] = true
	}
	for _, characters := range cast {
		for _, id := range characters {
			wanted[id] = true
		}
	}

	names, err := b.names(ctx, validIDs(slices.Sorted(maps.Keys(wanted))))
	if err != nil {
		return nil, err
	}

	return bookEntries(kind, titles, relations, cast, names), nil
}

func bookEntries(kind model.ExternalKind, titles, relations []sparqlRow, cast map[string][]string, names map[string]*itemNames) []spec.ExternalEntry {
	related := map[string][]entityLink{}
	parents := map[string][]entityLink{}
	for _, row := range relations {
		item := entityID(row.Item.Value)
		link := entityLink{id: entityID(row.Other.Value), links: number(row.Links.Value)}

		related[item] = append(related[item], link)
		if row.Up.Value == "true" {
			parents[item] = append(parents[item], link)
		}
	}

	entries := make([]spec.ExternalEntry, 0, len(titles))
	for _, row := range titles {
		id := entityID(row.Item.Value)
		listing, ok := bookListing(kind, id, number(row.Links.Value), names[id])
		if !ok {
			continue
		}
		listing.StartYear = number(row.Start.Value)

		entry := spec.ExternalEntry{
			ExternalListing: listing,
			Synonyms:        names[id].others(listing.Title, listing.TitleEn, listing.TitleJa),
			Related:         bookLinks(kind, related[id], names),
			Characters:      wikidataCharacters(cast[id], names),
		}
		if parent := bookLinks(kind, parents[id], names); len(parent) > 0 {
			entry.Parent = &parent[0]
		}

		entries = append(entries, entry)
	}

	return entries
}

func bookLinks(kind model.ExternalKind, links []entityLink, names map[string]*itemNames) []spec.ExternalListing {
	popularity := map[string]int{}
	for _, link := range links {
		popularity[link.id] = link.links
	}

	listings := make([]spec.ExternalListing, 0, len(links))
	for _, id := range byPopularity(links) {
		if listing, ok := bookListing(kind, id, popularity[id], names[id]); ok {
			listings = append(listings, listing)
		}
	}

	return listings
}

func bookListing(kind model.ExternalKind, id string, popularity int, names *itemNames) (spec.ExternalListing, bool) {
	if names == nil {
		return spec.ExternalListing{}, false
	}

	title := names.first(append([]string{defaultLanguage, englishLanguage}, names.codes...)...)
	if title == "" {
		return spec.ExternalListing{}, false
	}

	return spec.ExternalListing{
		Kind:       kind,
		ExternalID: id,
		Title:      title,
		TitleEn:    names.labels[englishLanguage],
		TitleJa:    names.labels[japaneseLanguage],
		Popularity: popularity,
	}, true
}
