package wikidata

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/external/engines/util"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	Client struct {
		*util.Source

		client       *httpclient.Client
		gatewayPause time.Duration
		classesMu    sync.Mutex
		classes      map[string]bool
	}

	Part struct {
		Name  string
		Kind  model.ExternalKind
		Query string
	}

	sparqlValue struct {
		Value string `json:"value"`
		Lang  string `json:"xml:lang"`
	}

	sparqlRow struct {
		Item        sparqlValue `json:"item"`
		Other       sparqlValue `json:"other"`
		Up          sparqlValue `json:"up"`
		Links       sparqlValue `json:"links"`
		Start       sparqlValue `json:"start"`
		English     sparqlValue `json:"english"`
		Default     sparqlValue `json:"default"`
		Label       sparqlValue `json:"label"`
		Alias       sparqlValue `json:"alias"`
		Code        sparqlValue `json:"code"`
		Character   sparqlValue `json:"character"`
		Class       sparqlValue `json:"class"`
		Description sparqlValue `json:"description"`
		Image       sparqlValue `json:"image"`
	}

	sparqlReply struct {
		Results struct {
			Bindings []sparqlRow `json:"bindings"`
		} `json:"results"`
	}

	partRow struct {
		sparqlRow

		kind model.ExternalKind
	}

	itemNames struct {
		labels  map[string]string
		aliases []sparqlValue
		codes   []string
	}

	entityLink struct {
		id    string
		links int
	}
)

const (
	GatewayPause = time.Minute

	wikidataURL      = "https://query.wikidata.org/sparql"
	wikidataSource   = "wikidata"
	wikidataTimeout  = 70 * time.Second
	wikidataAgent    = "fanfiction.moe/1.0 (https://fanfiction.moe)"
	entityPrefix     = "http://www.wikidata.org/entity/"
	defaultLanguage  = "mul"
	englishLanguage  = "en"
	japaneseLanguage = "ja"
	gatewayRetries   = 2

	titlesQuery = `SELECT ?item ?links (MIN(YEAR(?date)) AS ?start) WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  ?item wikibase:sitelinks ?links .
  OPTIONAL { { ?item wdt:P577 ?date } UNION { ?part wdt:P179 ?item . ?part wdt:P577 ?date } }
}
GROUP BY ?item ?links`
	characterClassesQuery = `SELECT DISTINCT ?class WHERE { ?class wdt:P279* wd:Q95074 . }`
	castQuery             = `SELECT DISTINCT ?item ?character ?class ?links WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  { ?character wdt:P1441 ?item } UNION { ?item wdt:P674 ?character }
  ?character wdt:P31 ?class ; wikibase:sitelinks ?links .
}`
	namesQuery = `SELECT ?item ?label ?alias WHERE {
  VALUES ?item { %s }
  { ?item rdfs:label ?label } UNION { ?item skos:altLabel ?alias }
}`
	characterDetailsQuery = `SELECT ?item ?description ?image WHERE {
  VALUES ?item { %s }
  OPTIONAL { ?item schema:description ?description . FILTER(LANG(?description) = "en") }
  OPTIONAL { ?item wdt:P18 ?image }
}`
	languagesQuery = `SELECT ?item ?code WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  ?item wdt:P407 ?language .
  ?language wdt:P424 ?code .
}`
	propertyQuery = `SELECT ?item ?code WHERE {
  VALUES ?item { %s }
  ?item wdt:%s ?code .
}`
)

var (
	wikidataID      = regexp.MustCompile(`^Q[1-9][0-9]*$`)
	timeoutMarker   = []byte("java.util.concurrent.TimeoutException")
	gatewayStatuses = []int{http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout}
)

func New(gatewayPause time.Duration, options ...httpclient.Option) *Client {
	return &Client{Source: util.NewSource(wikidataSource, 0), client: httpclient.New(wikidataTimeout, options...), gatewayPause: gatewayPause}
}

func (c *Client) Listings(ctx context.Context, parts []Part) ([]spec.ExternalListing, error) {
	var found []partRow
	for _, part := range parts {
		rows, err := c.listPart(ctx, part)
		if err != nil {
			return nil, err
		}

		for _, row := range rows {
			found = append(found, partRow{sparqlRow: row, kind: part.Kind})
		}
	}

	seen := map[string]bool{}
	var listings []spec.ExternalListing
	var untitled []partRow
	for _, row := range found {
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

		titled, ok := listing(row.kind, id, number(row.Links.Value), &itemNames{labels: labels})
		if !ok {
			untitled = append(untitled, row)
			continue
		}

		listings = append(listings, titled)
	}

	if len(untitled) == 0 {
		return listings, nil
	}

	ids := make([]string, 0, len(untitled))
	for _, row := range untitled {
		ids = append(ids, entityID(row.Item.Value))
	}

	names, err := patiently(ctx, c.gatewayPause, func() (map[string]*itemNames, error) {
		return c.names(ctx, ids)
	})
	if gatewayFailed(err) {
		logger.Ctx(ctx).Warn().Err(err).Int("titles", len(ids)).Msg("left out the titles without an English name because wikidata kept failing")

		return listings, nil
	}
	if err != nil {
		return nil, err
	}

	for _, row := range untitled {
		id := entityID(row.Item.Value)
		if titled, ok := listing(row.kind, id, number(row.Links.Value), names[id]); ok {
			listings = append(listings, titled)
		}
	}

	return listings, nil
}

func (c *Client) listPart(ctx context.Context, part Part) ([]sparqlRow, error) {
	rows, err := patiently(ctx, c.gatewayPause, func() ([]sparqlRow, error) {
		return c.rows(ctx, part.Name, part.Query)
	})
	if gatewayFailed(err) {
		logger.Ctx(ctx).Warn().Err(err).Str("part", part.Name).Msg("skipped part of a title list because wikidata kept failing")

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

func gatewayFailed(err error) bool {
	statusErr, ok := errors.AsType[*httpclient.StatusError](err)

	return ok && slices.Contains(gatewayStatuses, statusErr.StatusCode)
}

func (c *Client) Entries(ctx context.Context, kind model.ExternalKind, ids []string, relationsQuery string) ([]spec.ExternalEntry, error) {
	items := validIDs(ids)
	if len(items) == 0 {
		return nil, nil
	}

	titles, err := c.rows(ctx, "titles", fmt.Sprintf(titlesQuery, values(items)))
	if err != nil {
		return nil, err
	}

	var relations []sparqlRow
	if relationsQuery != "" {
		relations, err = c.rows(ctx, "relations", fmt.Sprintf(relationsQuery, values(items)))
		if err != nil {
			return nil, err
		}
	}

	cast, err := c.castOf(ctx, castQuery, items)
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

	names, err := c.names(ctx, validIDs(slices.Sorted(maps.Keys(wanted))))
	if err != nil {
		return nil, err
	}

	return titleEntries(kind, titles, relations, cast, names), nil
}

func (c *Client) Property(ctx context.Context, property string, ids []string) (map[string][]string, error) {
	items := validIDs(ids)
	if len(items) == 0 {
		return nil, nil
	}

	rows, err := c.rows(ctx, "property "+property, fmt.Sprintf(propertyQuery, values(items), property))
	if err != nil {
		return nil, err
	}

	found := make(map[string][]string, len(rows))
	for _, row := range rows {
		id := entityID(row.Item.Value)
		found[id] = append(found[id], row.Code.Value)
	}

	return found, nil
}

func titleEntries(kind model.ExternalKind, titles, relations []sparqlRow, cast map[string][]string, names map[string]*itemNames) []spec.ExternalEntry {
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
		titled, ok := listing(kind, id, number(row.Links.Value), names[id])
		if !ok {
			continue
		}
		titled.StartYear = number(row.Start.Value)

		entry := spec.ExternalEntry{
			ExternalListing: titled,
			Synonyms:        names[id].others(titled.Title, titled.TitleEn, titled.TitleJa),
			Related:         titleLinks(kind, related[id], names),
			Characters:      characters(cast[id], names),
		}
		if parent := titleLinks(kind, parents[id], names); len(parent) > 0 {
			entry.Parent = &parent[0]
		}

		entries = append(entries, entry)
	}

	return entries
}

func titleLinks(kind model.ExternalKind, links []entityLink, names map[string]*itemNames) []spec.ExternalListing {
	popularity := map[string]int{}
	for _, link := range links {
		popularity[link.id] = link.links
	}

	listings := make([]spec.ExternalListing, 0, len(links))
	for _, id := range byPopularity(links) {
		if titled, ok := listing(kind, id, popularity[id], names[id]); ok {
			listings = append(listings, titled)
		}
	}

	return listings
}

func listing(kind model.ExternalKind, id string, popularity int, names *itemNames) (spec.ExternalListing, bool) {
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

func (c *Client) rows(ctx context.Context, name, query string) ([]sparqlRow, error) {
	var reply sparqlReply
	if err := c.Call(ctx, name, func(ctx context.Context) error {
		resp, err := c.client.Do(ctx, httpclient.Request{
			Method: http.MethodPost,
			URL:    wikidataURL,
			Header: http.Header{"Accept": []string{"application/sparql-results+json"}, "User-Agent": []string{wikidataAgent}},
			Form:   url.Values{"query": []string{query}},
		})
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return &httpclient.StatusError{StatusCode: resp.StatusCode, Header: resp.Header}
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("read answer: %w", err)
		}

		if bytes.Contains(body, timeoutMarker) {
			return ErrQueryTimedOut
		}

		if err := json.Unmarshal(body, &reply); err != nil {
			return fmt.Errorf("unreadable answer: %w", err)
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return reply.Results.Bindings, nil
}

func (c *Client) characterClasses(ctx context.Context) (map[string]bool, error) {
	c.classesMu.Lock()
	defer c.classesMu.Unlock()

	if c.classes != nil {
		return c.classes, nil
	}

	rows, err := c.rows(ctx, "character classes", characterClassesQuery)
	if err != nil {
		return nil, err
	}

	classes := make(map[string]bool, len(rows))
	for _, row := range rows {
		classes[entityID(row.Class.Value)] = true
	}

	c.classes = classes

	return classes, nil
}

func (c *Client) Cast(ctx context.Context, query string, ids []string) (map[string][]spec.ExternalCharacter, error) {
	items := validIDs(ids)
	if len(items) == 0 {
		return nil, nil
	}

	cast, err := c.castOf(ctx, query, items)
	if err != nil || len(cast) == 0 {
		return nil, err
	}

	wanted := map[string]bool{}
	for _, members := range cast {
		for _, id := range members {
			wanted[id] = true
		}
	}

	names, err := c.names(ctx, slices.Sorted(maps.Keys(wanted)))
	if err != nil {
		return nil, err
	}

	found := make(map[string][]spec.ExternalCharacter, len(cast))
	for work, members := range cast {
		found[work] = characters(members, names)
	}

	return found, nil
}

func (c *Client) castOf(ctx context.Context, query string, works []string) (map[string][]string, error) {
	classes, err := c.characterClasses(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := c.rows(ctx, "characters", fmt.Sprintf(query, values(works)))
	if err != nil {
		return nil, err
	}

	byWork := map[string][]entityLink{}
	seen := map[[2]string]bool{}
	for _, row := range rows {
		work, character := entityID(row.Item.Value), entityID(row.Character.Value)
		if !classes[entityID(row.Class.Value)] || !wikidataID.MatchString(character) || seen[[2]string{work, character}] {
			continue
		}

		seen[[2]string{work, character}] = true
		byWork[work] = append(byWork[work], entityLink{id: character, links: number(row.Links.Value)})
	}

	cast := make(map[string][]string, len(byWork))
	for work, members := range byWork {
		cast[work] = byPopularity(members)
	}

	return cast, nil
}

func (c *Client) FetchCharacters(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error) {
	items := validIDs(ids)
	if len(items) == 0 {
		return nil, nil
	}

	rows, err := c.rows(ctx, "character details", fmt.Sprintf(characterDetailsQuery, values(items)))
	if err != nil {
		return nil, err
	}

	details := make([]spec.ExternalCharacterDetails, 0, len(rows))
	pictures := make(map[string]string, len(rows))
	for _, row := range rows {
		id := entityID(row.Item.Value)
		if slices.ContainsFunc(details, func(detail spec.ExternalCharacterDetails) bool { return detail.SourceID == id }) {
			continue
		}

		picture, err := commonsName(row.Image.Value)
		if err != nil {
			return nil, err
		}
		if picture != "" {
			pictures[id] = picture
		}

		details = append(details, spec.ExternalCharacterDetails{SourceID: id, Description: clean(row.Description.Value)})
	}
	if len(pictures) == 0 {
		return details, nil
	}

	files, err := c.commonsFiles(ctx, slices.Collect(maps.Values(pictures)))
	if err != nil {
		return nil, err
	}

	for i, detail := range details {
		if file, ok := files[pictures[detail.SourceID]]; ok {
			details[i].ImageURL = file.URL
			details[i].ImageCredit = file.Credit
			details[i].ImageSourceURL = file.SourceURL
		}
	}

	return details, nil
}

func (c *Client) names(ctx context.Context, ids []string) (map[string]*itemNames, error) {
	labelled, err := c.rows(ctx, "names", fmt.Sprintf(namesQuery, values(ids)))
	if err != nil {
		return nil, err
	}

	languages, err := c.rows(ctx, "languages", fmt.Sprintf(languagesQuery, values(ids)))
	if err != nil {
		return nil, err
	}

	byItem := map[string]*itemNames{}
	for _, row := range slices.Concat(labelled, languages) {
		id := entityID(row.Item.Value)
		item := byItem[id]
		if item == nil {
			item = &itemNames{labels: map[string]string{}}
			byItem[id] = item
		}

		switch {
		case row.Label.Value != "":
			item.labels[row.Label.Lang] = clean(row.Label.Value)
		case row.Alias.Value != "":
			item.aliases = append(item.aliases, sparqlValue{Value: clean(row.Alias.Value), Lang: row.Alias.Lang})
		case row.Code.Value != "":
			item.codes = append(item.codes, row.Code.Value)
		}
	}

	return byItem, nil
}

func (n *itemNames) first(languages ...string) string {
	for _, language := range languages {
		if label := n.labels[language]; label != "" {
			return label
		}
	}

	for _, language := range slices.Sorted(maps.Keys(n.labels)) {
		if label := n.labels[language]; label != "" {
			return label
		}
	}

	return ""
}

func (n *itemNames) others(taken ...string) []string {
	all := make([]sparqlValue, 0, len(n.labels)+len(n.aliases))
	for language, label := range n.labels {
		all = append(all, sparqlValue{Value: label, Lang: language})
	}
	all = append(all, n.aliases...)

	slices.SortFunc(all, func(a, b sparqlValue) int {
		return cmp.Or(cmp.Compare(a.Lang, b.Lang), cmp.Compare(a.Value, b.Value))
	})

	seen := map[string]bool{}
	for _, name := range taken {
		seen[strings.ToLower(name)] = true
	}

	others := make([]string, 0, len(all))
	for _, name := range all {
		key := strings.ToLower(name.Value)
		if name.Value == "" || seen[key] {
			continue
		}

		seen[key] = true
		others = append(others, name.Value)
	}

	return others
}

func characters(ids []string, names map[string]*itemNames) []spec.ExternalCharacter {
	found := make([]spec.ExternalCharacter, 0, len(ids))
	for _, id := range ids {
		item := names[id]
		if item == nil {
			continue
		}

		name := item.first(englishLanguage, defaultLanguage)
		if name == "" {
			continue
		}

		found = append(found, spec.ExternalCharacter{Source: wikidataSource, SourceID: id, Name: name, Aliases: item.others(name)})
	}

	return found
}

func byPopularity(links []entityLink) []string {
	slices.SortFunc(links, func(a, b entityLink) int {
		return cmp.Or(cmp.Compare(b.links, a.links), cmp.Compare(len(a.id), len(b.id)), cmp.Compare(a.id, b.id))
	})

	ids := make([]string, 0, len(links))
	for _, link := range links {
		if len(ids) == 0 || ids[len(ids)-1] != link.id {
			ids = append(ids, link.id)
		}
	}

	return ids
}

func validIDs(ids []string) []string {
	valid := make([]string, 0, len(ids))
	for _, id := range ids {
		if wikidataID.MatchString(id) {
			valid = append(valid, id)
		}
	}

	return valid
}

func values(ids []string) string {
	return "wd:" + strings.Join(ids, " wd:")
}

func entityID(uri string) string {
	return strings.TrimPrefix(uri, entityPrefix)
}

func clean(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func number(value string) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return parsed
}
