package games

import (
	"fanfiction.moe/internal/external/wikidata"
	"fanfiction.moe/internal/model"
)

type (
	Engine struct {
		*wikidata.Engine
	}
)

const (
	gamesMediaType = "games"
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

func New(client *wikidata.Client) *Engine {
	return &Engine{Engine: wikidata.NewEngine(client, wikidata.Catalogue{
		MediaType: gamesMediaType,
		Parts:     wikidata.TenParts(gamesMediaType, model.ExternalKindGame, gamesQuery, seriesQuery),
		Relations: relationsQuery,
	})}
}
