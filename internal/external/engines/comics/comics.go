package comics

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"fanfiction.moe/internal/external/wikidata"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/settings"
)

type (
	Engine struct {
		*wikidata.Engine

		vine *comicVine
	}
)

const (
	comicsMediaType = "comics"
	vineIDProperty  = "P5905"
	titleClasses    = "wd:Q14406742 wd:Q1004 wd:Q838795 wd:Q21191134 wd:Q213369 wd:Q725377 wd:Q1760610"
	mangaClasses    = "wd:Q21198342 wd:Q8274 wd:Q562214 wd:Q754669"
	heroClasses     = "wd:Q1114461 wd:Q15720567 wd:Q14623646"

	titlesQuery = `SELECT DISTINCT ?item ?links ?english ?default WHERE {
  VALUES ?class { ` + titleClasses + ` }
  ?item wdt:P31 ?class ; wikibase:sitelinks ?links .
  FILTER(?links > 0)
  FILTER NOT EXISTS { VALUES ?manga { ` + mangaClasses + ` } ?item wdt:P31 ?manga . }
  OPTIONAL { ?item rdfs:label ?english . FILTER(LANG(?english) = "en") }
  OPTIONAL { ?item rdfs:label ?default . FILTER(LANG(?default) = "mul") }
}`
	heroesQuery = `SELECT DISTINCT ?item ?links ?english ?default WHERE {
  VALUES ?class { ` + heroClasses + ` }
  ?item wdt:P31 ?class ; wikibase:sitelinks ?links ; wdt:` + vineIDProperty + ` ?vine .
  FILTER(?links > 0)
  FILTER(STRSTARTS(?vine, "` + vineCharacterPrefix + `-") || STRSTARTS(?vine, "` + vineTeamPrefix + `-"))
  OPTIONAL { ?item rdfs:label ?english . FILTER(LANG(?english) = "en") }
  OPTIONAL { ?item rdfs:label ?default . FILTER(LANG(?default) = "mul") }
}`
	relationsQuery = `SELECT DISTINCT ?item ?other ?up ?links WHERE {
  hint:Query hint:optimizer "None" .
  VALUES ?item { %s }
  { ?item wdt:P179 ?other . BIND(true AS ?up) } UNION { ?other wdt:P179 ?item . BIND(false AS ?up) }
  VALUES ?type { ` + titleClasses + ` }
  ?other wdt:P31 ?type ; wikibase:sitelinks ?links .
  FILTER(?links > 0)
  FILTER NOT EXISTS { VALUES ?manga { ` + mangaClasses + ` } ?other wdt:P31 ?manga . }
}`
)

func New(client *wikidata.Client, settingsSvc settings.Service) *Engine {
	return &Engine{
		Engine: wikidata.NewEngine(client, wikidata.Catalogue{
			MediaType: comicsMediaType,
			Parts: []wikidata.Part{
				{Name: "comic characters and teams", Kind: model.ExternalKindComicCharacter, Query: heroesQuery},
				{Name: "comic titles", Kind: model.ExternalKindComic, Query: titlesQuery},
			},
			Relations: relationsQuery,
		}),
		vine: newComicVine(settingsSvc, vineGap),
	}
}

func (e *Engine) List(ctx context.Context) ([]spec.ExternalListing, error) {
	if e.vine.apiKey(ctx) == "" {
		return nil, nil
	}

	listings, err := e.Engine.List(ctx)
	if err != nil {
		return nil, err
	}

	return oneForEachName(listings), nil
}

func oneForEachName(listings []spec.ExternalListing) []spec.ExternalListing {
	slices.SortStableFunc(listings, func(a, b spec.ExternalListing) int {
		return cmp.Or(cmp.Compare(rank(a.Kind), rank(b.Kind)), cmp.Compare(b.Popularity, a.Popularity))
	})

	seen := map[string]bool{}

	return slices.DeleteFunc(listings, func(listing spec.ExternalListing) bool {
		name := strings.ToLower(listing.Title)
		if seen[name] {
			return true
		}
		seen[name] = true

		return false
	})
}

func rank(kind model.ExternalKind) int {
	if kind == model.ExternalKindComicCharacter {
		return 0
	}

	return 1
}

func (e *Engine) Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	relations := relationsQuery
	if kind == model.ExternalKindComicCharacter {
		relations = ""
	}

	entries, err := e.Entries(ctx, kind, ids, relations)
	if err != nil || len(entries) == 0 {
		return nil, err
	}

	vineIDs, err := e.Property(ctx, vineIDProperty, ids)
	if err != nil {
		return nil, err
	}

	for i := range entries {
		vineID, ok := usableVineID(vineIDs[entries[i].ExternalID])
		if !ok {
			continue
		}

		cast, err := e.vine.cast(ctx, vineID)
		if err != nil {
			return nil, err
		}

		if len(cast) > 0 {
			entries[i].Characters = cast
		}
	}

	return entries, nil
}

func (e *Engine) FetchCharacters(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error) {
	fromWikidata, err := e.Client.FetchCharacters(ctx, ids)
	if err != nil {
		return nil, err
	}

	fromVine, err := e.vine.characterDetails(ctx, ids)
	if err != nil {
		return nil, err
	}

	return slices.Concat(fromWikidata, fromVine), nil
}
