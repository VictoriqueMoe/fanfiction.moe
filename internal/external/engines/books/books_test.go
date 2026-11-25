package books

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/external/wikidata"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	roundTripFunc func(req *http.Request) (*http.Response, error)

	wikidataStub struct {
		mu          sync.Mutex
		answers     map[string]string
		asked       []string
		refuseFirst bool
		failing     string
		failures    int
	}
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func (s *wikidataStub) books() *Engine {
	return New(wikidata.New(0, httpclient.WithTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}

		form, err := url.ParseQuery(string(body))
		if err != nil {
			return nil, err
		}

		query := form.Get("query")
		name := queryName(query)

		s.mu.Lock()
		refuse := s.refuseFirst && len(s.asked) == 0
		s.asked = append(s.asked, query)
		answer := s.answers[name]
		gatewayDown := s.failing != "" && strings.Contains(query, s.failing) && s.failures > 0
		if gatewayDown {
			s.failures--
		}
		s.mu.Unlock()

		if refuse {
			return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": []string{"1"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}

		if gatewayDown {
			return &http.Response{StatusCode: http.StatusBadGateway, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		}

		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"results":{"bindings":[` + answer + `]}}`))}, nil
	}))))
}

func (s *wikidataStub) count(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	for _, query := range s.asked {
		if queryName(query) == name {
			count++
		}
	}

	return count
}

func queryName(query string) string {
	switch {
	case strings.Contains(query, "wdt:P279*"):
		return "classes"
	case strings.Contains(query, "skos:altLabel"):
		return "names"
	case strings.Contains(query, "wdt:P424"):
		return "languages"
	case strings.Contains(query, "schema:description"):
		return "character details"
	case strings.Contains(query, "wdt:P1441"):
		return "characters"
	case strings.Contains(query, "?up"):
		return "relations"
	case strings.Contains(query, "MIN(YEAR"):
		return "titles"
	case strings.Contains(query, "?part wdt:P31"):
		return "series"
	default:
		return "novels"
	}
}

func entity(id string) string {
	return `{"type":"uri","value":"http://www.wikidata.org/entity/` + id + `"}`
}

func literal(value string) string {
	return `{"type":"literal","value":"` + value + `"}`
}

func label(language, value string) string {
	return `{"type":"literal","xml:lang":"` + language + `","value":"` + value + `"}`
}

func TestBooksFetch_BuildsEachTitleWithItsSeriesAndCast(t *testing.T) {
	// given the first Harry Potter novel and its series as Wikidata holds them
	stub := &wikidataStub{answers: map[string]string{
		"titles": strings.Join([]string{
			`{"item":` + entity("Q8337") + `,"links":` + literal("171") + `,"start":` + literal("1997") + `}`,
			`{"item":` + entity("Q43361") + `,"links":` + literal("104") + `,"start":` + literal("1997") + `}`,
		}, ","),
		"relations": strings.Join([]string{
			`{"item":` + entity("Q43361") + `,"other":` + entity("Q8337") + `,"up":` + literal("true") + `,"links":` + literal("171") + `}`,
			`{"item":` + entity("Q8337") + `,"other":` + entity("Q47209") + `,"up":` + literal("false") + `,"links":` + literal("97") + `}`,
			`{"item":` + entity("Q8337") + `,"other":` + entity("Q43361") + `,"up":` + literal("false") + `,"links":` + literal("104") + `}`,
		}, ","),
		"classes": `{"class":` + entity("Q3658341") + `},{"class":` + entity("Q15298259") + `}`,
		"characters": strings.Join([]string{
			`{"item":` + entity("Q43361") + `,"character":` + entity("Q712548") + `,"class":` + entity("Q3658341") + `,"links":` + literal("83") + `}`,
			`{"item":` + entity("Q43361") + `,"character":` + entity("Q3244512") + `,"class":` + entity("Q3658341") + `,"links":` + literal("90") + `}`,
			`{"item":` + entity("Q43361") + `,"character":` + entity("Q3244512") + `,"class":` + entity("Q15298259") + `,"links":` + literal("90") + `}`,
			`{"item":` + entity("Q43361") + `,"character":` + entity("Q2000") + `,"class":` + entity("Q28872880") + `,"links":` + literal("40") + `}`,
		}, ","),
		"names": strings.Join([]string{
			`{"item":` + entity("Q8337") + `,"label":` + label("mul", "Harry Potter") + `}`,
			`{"item":` + entity("Q8337") + `,"label":` + label("en", "Harry Potter") + `}`,
			`{"item":` + entity("Q8337") + `,"label":` + label("ru", "Гарри Поттер") + `}`,
			`{"item":` + entity("Q8337") + `,"alias":` + label("en", "HP") + `}`,
			`{"item":` + entity("Q43361") + `,"label":` + label("en", "Harry Potter and the Philosopher's Stone") + `}`,
			`{"item":` + entity("Q43361") + `,"label":` + label("ja", "ハリー・ポッターと賢者の石") + `}`,
			`{"item":` + entity("Q43361") + `,"label":` + label("es", "Harry Potter y la piedra filosofal") + `}`,
			`{"item":` + entity("Q47209") + `,"label":` + label("en", "Harry Potter and the Chamber of Secrets") + `}`,
			`{"item":` + entity("Q3244512") + `,"label":` + label("en", "Harry  Potter") + `}`,
			`{"item":` + entity("Q3244512") + `,"label":` + label("fr", "Harry Potter") + `}`,
			`{"item":` + entity("Q3244512") + `,"label":` + label("ru", "Гарри Поттер") + `}`,
			`{"item":` + entity("Q3244512") + `,"alias":` + label("en", "The Boy Who Lived") + `}`,
			`{"item":` + entity("Q712548") + `,"label":` + label("en", "Albus Dumbledore") + `}`,
		}, ","),
		"languages": `{"item":` + entity("Q43361") + `,"code":` + literal("en") + `}`,
	}}

	// when
	got, err := stub.books().Fetch(context.Background(), model.ExternalKindBook, []string{"Q8337", "Q1 OR 1=1", "Q43361"})

	// then the spell is not in the cast, the series is the novel's parent, and both books of the series come along
	require.NoError(t, err)
	series := spec.ExternalListing{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q8337"}, Title: "Harry Potter", TitleEn: "Harry Potter", Popularity: 171}
	stone := spec.ExternalListing{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q43361"}, Title: "Harry Potter and the Philosopher's Stone", TitleEn: "Harry Potter and the Philosopher's Stone", TitleJa: "ハリー・ポッターと賢者の石", Popularity: 104}
	chamber := spec.ExternalListing{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q47209"}, Title: "Harry Potter and the Chamber of Secrets", TitleEn: "Harry Potter and the Chamber of Secrets", Popularity: 97}

	seriesEntry := series
	seriesEntry.StartYear = 1997
	stoneEntry := stone
	stoneEntry.StartYear = 1997

	assert.Equal(t, []spec.ExternalEntry{
		{
			ExternalListing: seriesEntry,
			Synonyms:        []string{"HP", "Гарри Поттер"},
			Related:         []spec.ExternalListing{stone, chamber},
			Characters:      []spec.ExternalCharacter{},
		},
		{
			ExternalListing: stoneEntry,
			Synonyms:        []string{"Harry Potter y la piedra filosofal"},
			Parent:          &series,
			Related:         []spec.ExternalListing{series},
			Characters: []spec.ExternalCharacter{
				{Source: "wikidata", SourceID: "Q3244512", Name: "Harry Potter", Aliases: []string{"The Boy Who Lived", "Гарри Поттер"}},
				{Source: "wikidata", SourceID: "Q712548", Name: "Albus Dumbledore", Aliases: []string{}},
			},
		},
	}, got)
	for _, query := range stub.asked {
		assert.NotContains(t, query, "OR 1=1")
	}
}

func TestBooksFetch_AsksForWhatCountsAsACharacterOnlyOnce(t *testing.T) {
	// given
	stub := &wikidataStub{answers: map[string]string{}}
	books := stub.books()

	// when
	_, err := books.Fetch(context.Background(), model.ExternalKindBook, []string{"Q1"})
	require.NoError(t, err)
	_, err = books.Fetch(context.Background(), model.ExternalKindBook, []string{"Q2"})

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, stub.count("classes"))
	assert.Equal(t, 2, stub.count("characters"))
}

func TestBooksFetchCharacters_TakesEachCharactersEnglishDescription(t *testing.T) {
	// given
	stub := &wikidataStub{answers: map[string]string{
		"character details": `{"item":` + entity("Q3244512") + `,"description":` + label("en", "fictional  character in the Harry Potter series") + `}`,
	}}

	// when
	got, err := stub.books().FetchCharacters(context.Background(), []string{"Q3244512", "not an item"})

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalCharacterDetails{{SourceID: "Q3244512", Description: "fictional character in the Harry Potter series"}}, got)
	require.Len(t, stub.asked, 1)
	assert.NotContains(t, stub.asked[0], "not an item")
}

func TestBooksFetchCharacters_AddsTheCommonsPictureWithItsCredit(t *testing.T) {
	// given Wikidata names a picture for Harry Potter and Commons holds it
	answer := func(body string) *http.Response {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
	}
	books := New(wikidata.New(0, httpclient.WithTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "commons.wikimedia.org" {
			return answer(`{"query":{"pages":[{"title":"File:Daniel Radcliffe as Harry Potter.jpg","imageinfo":[{
				"thumburl":"https://upload.wikimedia.org/thumb/radcliffe.jpg",
				"descriptionurl":"https://commons.wikimedia.org/wiki/File:Daniel_Radcliffe_as_Harry_Potter.jpg",
				"extmetadata":{"Artist":{"value":"Joella Marano"},"LicenseShortName":{"value":"CC BY-SA 2.0"}}}]}]}}`), nil
		}

		return answer(`{"results":{"bindings":[{"item":` + entity("Q3244512") + `,"description":` + label("en", "main character") +
			`,"image":{"type":"uri","value":"http://commons.wikimedia.org/wiki/Special:FilePath/Daniel%20Radcliffe%20as%20Harry%20Potter.jpg"}}]}}`), nil
	}))))

	// when
	got, err := books.FetchCharacters(context.Background(), []string{"Q3244512"})

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalCharacterDetails{{
		SourceID:       "Q3244512",
		Description:    "main character",
		ImageURL:       "https://upload.wikimedia.org/thumb/radcliffe.jpg",
		ImageCredit:    "Joella Marano, CC BY-SA 2.0",
		ImageSourceURL: "https://commons.wikimedia.org/wiki/File:Daniel_Radcliffe_as_Harry_Potter.jpg",
	}}, got)
}

func TestBooksFetch_SendsNothingWhenNoIDIsAWikidataItem(t *testing.T) {
	// given
	stub := &wikidataStub{answers: map[string]string{}}

	// when
	got, err := stub.books().Fetch(context.Background(), model.ExternalKindBook, []string{"16498", "Q0", ""})

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, stub.asked)
}

func TestBooksList_SaysWhenWikidataRanOutOfTimeHalfwayThroughItsAnswer(t *testing.T) {
	// given Wikidata answered 200, started the rows, then ran past its deadline and wrote the exception into the body
	body := `{"head":{"vars":["item"]},"results":{"bindings":[{"item":` + entity("Q161531") + `},` + "\nSPARQL-QUERY: queryStr=SELECT ?item\njava.util.concurrent.TimeoutException\n"
	books := New(wikidata.New(0, httpclient.WithTransport(roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	}))))

	// when
	_, err := books.List(context.Background())

	// then
	assert.ErrorIs(t, err, wikidata.ErrQueryTimedOut)
	assert.ErrorIs(t, err, engine.ErrUnavailable)
	assert.ErrorContains(t, err, "wikidata books")
}

func TestBooksList_WaitsOutARateLimitAndCarriesOn(t *testing.T) {
	// given Wikidata refuses the first part of the list for a second
	stub := &wikidataStub{refuseFirst: true, answers: map[string]string{
		"novels": `{"item":` + entity("Q161531") + `,"links":` + literal("97") + `,"english":` + label("en", "War and Peace") + `}`,
	}}

	// when
	got, err := stub.books().List(context.Background())

	// then the refused part was asked again and the list is whole
	require.NoError(t, err)
	assert.Equal(t, 11, stub.count("novels"))
	assert.Len(t, got, 1)
}

func TestBooksList_AsksAgainAfterABadGatewayAndCarriesOn(t *testing.T) {
	// given Wikidata answers 502 twice for one part of the list and then recovers
	stub := &wikidataStub{failing: `"3")`, failures: 2, answers: map[string]string{
		"novels": `{"item":` + entity("Q161531") + `,"links":` + literal("97") + `,"english":` + label("en", "War and Peace") + `}`,
	}}

	// when
	got, err := stub.books().List(context.Background())

	// then that part was asked three times and the other nine once
	require.NoError(t, err)
	assert.Equal(t, 12, stub.count("novels"))
	assert.Len(t, got, 1)
}

func TestBooksList_SkipsAPartThatKeepsAnsweringBadGatewayAndKeepsTheRest(t *testing.T) {
	// given Wikidata answers 502 for one part of the list however often it is asked
	stub := &wikidataStub{failing: `"3")`, failures: 100, answers: map[string]string{
		"novels": `{"item":` + entity("Q161531") + `,"links":` + literal("97") + `,"english":` + label("en", "War and Peace") + `}`,
	}}

	// when
	got, err := stub.books().List(context.Background())

	// then that part was given up after two more tries and the list still came back
	require.NoError(t, err)
	assert.Equal(t, 12, stub.count("novels"))
	assert.Len(t, got, 1)
}

func TestBooksList_TakesNovelsAndSeriesOnceAndNamesTheOnesWithoutAnEnglishTitle(t *testing.T) {
	// given a novel listed under both forms, a series that is also a novel, and a Polish novel with no English or default title
	stub := &wikidataStub{answers: map[string]string{
		"novels": strings.Join([]string{
			`{"item":` + entity("Q161531") + `,"links":` + literal("97") + `,"english":` + label("en", "War and Peace") + `}`,
			`{"item":` + entity("Q161531") + `,"links":` + literal("97") + `,"english":` + label("en", "War and Peace") + `}`,
			`{"item":` + entity("Q15228") + `,"links":` + literal("149") + `,"english":` + label("en", "The Lord of the Rings") + `}`,
			`{"item":` + entity("Q2000000") + `,"links":` + literal("3") + `}`,
		}, ","),
		"series": strings.Join([]string{
			`{"item":` + entity("Q8337") + `,"links":` + literal("171") + `,"english":` + label("en", "Harry Potter") + `,"default":` + label("mul", "Harry Potter") + `}`,
			`{"item":` + entity("Q15228") + `,"links":` + literal("149") + `,"english":` + label("en", "The Lord of the Rings") + `}`,
		}, ","),
		"names": strings.Join([]string{
			`{"item":` + entity("Q2000000") + `,"label":` + label("de", "Die Puppe") + `}`,
			`{"item":` + entity("Q2000000") + `,"label":` + label("pl", "Lalka") + `}`,
		}, ","),
		"languages": `{"item":` + entity("Q2000000") + `,"code":` + literal("pl") + `}`,
	}}

	// when
	got, err := stub.books().List(context.Background())

	// then the novels came in ten parts, and the Polish novel goes by its Polish title
	require.NoError(t, err)
	assert.Equal(t, 10, stub.count("novels"))
	assert.Equal(t, []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q161531"}, Title: "War and Peace", TitleEn: "War and Peace", Popularity: 97},
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q15228"}, Title: "The Lord of the Rings", TitleEn: "The Lord of the Rings", Popularity: 149},
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q8337"}, Title: "Harry Potter", TitleEn: "Harry Potter", Popularity: 171},
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindBook, ExternalID: "Q2000000"}, Title: "Lalka", Popularity: 3},
	}, got)
}
