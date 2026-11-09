package games

import (
	"context"
	"fmt"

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
	gamesMediaType = "games"
	gameParts      = 10
	gameClass      = "wd:Q7889"
	seriesClass    = "wd:Q7058673"

	gamesQuery = `SELECT ?item ?links ?english ?default WHERE {
  hint:Query hint:optimizer "None" .
  ?item wdt:P31 ` + gameClass + ` .
  FILTER(STRENDS(STR(?item), "%d"))
  ?item wikibase:sitelinks ?links .
  FILTER(?links > 0)
  OPTIONAL { ?item rdfs:label ?english . FILTER(LANG(?english) = "en") }
  OPTIONAL { ?item rdfs:label ?default . FILTER(LANG(?default) = "mul") }
}`
	seriesQuery = `SELECT DISTINCT ?item ?links ?english ?default WHERE {
  ?part wdt:P31 ` + gameClass + ` ; wdt:P179 ?item .
  ?item wdt:P31 ` + seriesClass + ` ; wikibase:sitelinks ?links .
  FILTER(?links > 0)
  OPTIONAL { ?item rdfs:label ?english . FILTER(LANG(?english) = "en") }
  OPTIONAL { ?item rdfs:label ?default . FILTER(LANG(?default) = "mul") }
}`
	relationsQuery = `SELECT DISTINCT ?item ?other ?up ?links WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  { ?item wdt:P179 ?other . BIND(true AS ?up) } UNION { ?other wdt:P179 ?item . BIND(false AS ?up) }
  VALUES ?type { ` + gameClass + ` ` + seriesClass + ` }
  ?other wdt:P31 ?type ; wikibase:sitelinks ?links .
  FILTER(?links > 0)
}`
)

func New(data *wikidata.Client) *Engine {
	return &Engine{Client: data}
}

func (e *Engine) MediaType() string {
	return gamesMediaType
}

func (e *Engine) List(ctx context.Context) ([]spec.ExternalListing, error) {
	parts := make([]wikidata.Part, 0, gameParts+1)
	for digit := range gameParts {
		parts = append(parts, wikidata.Part{Name: "games", Kind: model.ExternalKindGame, Query: fmt.Sprintf(gamesQuery, digit)})
	}

	return e.Listings(ctx, append(parts, wikidata.Part{Name: "game series", Kind: model.ExternalKindGame, Query: seriesQuery}))
}

func (e *Engine) Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	return e.Entries(ctx, kind, ids, relationsQuery)
}
