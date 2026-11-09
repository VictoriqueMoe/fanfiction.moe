package books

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
	booksMediaType  = "books"
	novelsParts     = 10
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

func New(data *wikidata.Client) *Engine {
	return &Engine{Client: data}
}

func (b *Engine) MediaType() string {
	return booksMediaType
}

func (b *Engine) List(ctx context.Context) ([]spec.ExternalListing, error) {
	parts := make([]wikidata.Part, 0, novelsParts+1)
	for digit := range novelsParts {
		parts = append(parts, wikidata.Part{Name: "novels", Kind: model.ExternalKindBook, Query: fmt.Sprintf(novelsQuery, digit)})
	}

	return b.Listings(ctx, append(parts, wikidata.Part{Name: "series", Kind: model.ExternalKindBook, Query: seriesQuery}))
}

func (b *Engine) Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	return b.Entries(ctx, kind, ids, relationsQuery)
}
