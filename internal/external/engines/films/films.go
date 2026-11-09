package films

import (
	"context"
	"fmt"
	"slices"

	"fanfiction.moe/internal/external/wikidata"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	Engine struct {
		*wikidata.Client
	}
)

const (
	filmsMediaType = "films"
	filmParts      = 10
	filmClasses    = "wd:Q11424 wd:Q202866 wd:Q29168811"
	seriesClasses  = "wd:Q24856 wd:Q196600"
	animeFilm      = "wd:Q20650540"
	minFilmPages   = "3"

	filmsQuery = `SELECT ?item ?links ?english ?default WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?class { ` + filmClasses + ` }
  ?item wdt:P31 ?class .
  FILTER(STRENDS(STR(?item), "%d"))
  ?item wikibase:sitelinks ?links .
  FILTER(?links >= ` + minFilmPages + `)
  FILTER NOT EXISTS { ?item wdt:P31 ` + animeFilm + ` . }
  OPTIONAL { ?item rdfs:label ?english . FILTER(LANG(?english) = "en") }
  OPTIONAL { ?item rdfs:label ?default . FILTER(LANG(?default) = "mul") }
}`
	seriesQuery = `SELECT DISTINCT ?item ?links ?english ?default WHERE {
  VALUES ?film { ` + filmClasses + ` }
  VALUES ?class { ` + seriesClasses + ` }
  ?part wdt:P31 ?film ; wdt:P179|wdt:P8345 ?item .
  ?item wdt:P31 ?class ; wikibase:sitelinks ?links .
  FILTER(?links > 0)
  OPTIONAL { ?item rdfs:label ?english . FILTER(LANG(?english) = "en") }
  OPTIONAL { ?item rdfs:label ?default . FILTER(LANG(?default) = "mul") }
}`
	relationsQuery = `SELECT DISTINCT ?item ?other ?up ?links WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  { ?item wdt:P179 ?other . BIND(true AS ?up) } UNION { ?other wdt:P179 ?item . BIND(false AS ?up) }
  VALUES ?type { ` + filmClasses + ` ` + seriesClasses + ` }
  ?other wdt:P31 ?type ; wikibase:sitelinks ?links .
  FILTER(?links >= ` + minFilmPages + ` || (?type IN (wd:Q24856, wd:Q196600) && ?links > 0))
  FILTER NOT EXISTS { ?other wdt:P31 ` + animeFilm + ` . }
}`
	playedQuery = `SELECT DISTINCT ?item ?character ?class ?links WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  ?item p:P161 ?role .
  ?role pq:P453 ?character .
  ?character wdt:P31 ?class ; wikibase:sitelinks ?links .
}`
)

func New(data *wikidata.Client) *Engine {
	return &Engine{Client: data}
}

func (e *Engine) MediaType() string {
	return filmsMediaType
}

func (e *Engine) List(ctx context.Context) ([]spec.ExternalListing, error) {
	parts := make([]wikidata.Part, 0, filmParts+1)
	for digit := range filmParts {
		parts = append(parts, wikidata.Part{Name: "films", Kind: model.ExternalKindFilm, Query: fmt.Sprintf(filmsQuery, digit)})
	}

	return e.Listings(ctx, append(parts, wikidata.Part{Name: "film series", Kind: model.ExternalKindFilm, Query: seriesQuery}))
}

func (e *Engine) Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	entries, err := e.Entries(ctx, kind, ids, relationsQuery)
	if err != nil || len(entries) == 0 {
		return nil, err
	}

	played, err := e.Cast(ctx, playedQuery, ids)
	if err != nil {
		return nil, err
	}

	for i := range entries {
		entries[i].Characters = rolesFirst(played[entries[i].ExternalID], entries[i].Characters)
	}

	return entries, nil
}

func rolesFirst(played, others []spec.ExternalCharacter) []spec.ExternalCharacter {
	seen := map[string]bool{}
	cast := make([]spec.ExternalCharacter, 0, len(played)+len(others))
	for _, character := range slices.Concat(played, others) {
		if seen[character.SourceID] {
			continue
		}

		seen[character.SourceID] = true
		cast = append(cast, character)
	}

	return cast
}
