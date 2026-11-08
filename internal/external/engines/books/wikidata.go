package books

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

	"fanfiction.moe/internal/external/engines/util"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model/spec"
)

type (
	wikidata struct {
		*util.Source

		client       *httpclient.Client
		gatewayPause time.Duration
		classesMu    sync.Mutex
		classes      map[string]bool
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
	}

	sparqlReply struct {
		Results struct {
			Bindings []sparqlRow `json:"bindings"`
		} `json:"results"`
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
	wikidataURL      = "https://query.wikidata.org/sparql"
	wikidataSource   = "wikidata"
	wikidataTimeout  = 70 * time.Second
	gatewayPause     = time.Minute
	wikidataAgent    = "fanfiction.moe/1.0 (https://fanfiction.moe)"
	entityPrefix     = "http://www.wikidata.org/entity/"
	defaultLanguage  = "mul"
	englishLanguage  = "en"
	japaneseLanguage = "ja"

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
	characterDetailsQuery = `SELECT ?item ?description WHERE {
  VALUES ?item { %s }
  ?item schema:description ?description .
  FILTER(LANG(?description) = "en")
}`
	languagesQuery = `SELECT ?item ?code WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  ?item wdt:P407 ?language .
  ?language wdt:P424 ?code .
}`
)

var (
	wikidataID      = regexp.MustCompile(`^Q[1-9][0-9]*$`)
	timeoutMarker   = []byte("java.util.concurrent.TimeoutException")
	gatewayStatuses = []int{http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout}
)

func newWikidata() *wikidata {
	return &wikidata{Source: util.NewSource(wikidataSource, 0), client: httpclient.New(wikidataTimeout), gatewayPause: gatewayPause}
}

func gatewayFailed(err error) bool {
	statusErr, ok := errors.AsType[*httpclient.StatusError](err)

	return ok && slices.Contains(gatewayStatuses, statusErr.StatusCode)
}

func (w *wikidata) rows(ctx context.Context, name, query string) ([]sparqlRow, error) {
	var reply sparqlReply
	if err := w.Call(ctx, name, func(ctx context.Context) error {
		resp, err := w.client.Do(ctx, httpclient.Request{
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
			return errQueryTimedOut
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

func (w *wikidata) characterClasses(ctx context.Context) (map[string]bool, error) {
	w.classesMu.Lock()
	defer w.classesMu.Unlock()

	if w.classes != nil {
		return w.classes, nil
	}

	rows, err := w.rows(ctx, "character classes", characterClassesQuery)
	if err != nil {
		return nil, err
	}

	classes := make(map[string]bool, len(rows))
	for _, row := range rows {
		classes[entityID(row.Class.Value)] = true
	}

	w.classes = classes

	return classes, nil
}

func (w *wikidata) castOf(ctx context.Context, works []string) (map[string][]string, error) {
	classes, err := w.characterClasses(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := w.rows(ctx, "characters", fmt.Sprintf(castQuery, values(works)))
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

func (w *wikidata) FetchCharacters(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error) {
	items := validIDs(ids)
	if len(items) == 0 {
		return nil, nil
	}

	rows, err := w.rows(ctx, "character details", fmt.Sprintf(characterDetailsQuery, values(items)))
	if err != nil {
		return nil, err
	}

	details := make([]spec.ExternalCharacterDetails, 0, len(rows))
	for _, row := range rows {
		details = append(details, spec.ExternalCharacterDetails{SourceID: entityID(row.Item.Value), Description: clean(row.Description.Value)})
	}

	return details, nil
}

func (w *wikidata) names(ctx context.Context, ids []string) (map[string]*itemNames, error) {
	labelled, err := w.rows(ctx, "names", fmt.Sprintf(namesQuery, values(ids)))
	if err != nil {
		return nil, err
	}

	languages, err := w.rows(ctx, "languages", fmt.Sprintf(languagesQuery, values(ids)))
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

func wikidataCharacters(ids []string, names map[string]*itemNames) []spec.ExternalCharacter {
	characters := make([]spec.ExternalCharacter, 0, len(ids))
	for _, id := range ids {
		item := names[id]
		if item == nil {
			continue
		}

		name := item.first(englishLanguage, defaultLanguage)
		if name == "" {
			continue
		}

		characters = append(characters, spec.ExternalCharacter{Source: wikidataSource, SourceID: id, Name: name, Aliases: item.others(name)})
	}

	return characters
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
