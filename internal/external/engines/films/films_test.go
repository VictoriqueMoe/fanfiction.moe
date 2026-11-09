package films

import (
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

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
		mu      sync.Mutex
		answers map[string]string
		asked   []string
	}
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func (s *wikidataStub) engine() *Engine {
	return New(wikidata.New(0, httpclient.WithTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}

		form, err := url.ParseQuery(string(body))
		if err != nil {
			return nil, err
		}

		name := queryName(form.Get("query"))

		s.mu.Lock()
		defer s.mu.Unlock()
		s.asked = append(s.asked, name)

		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"results":{"bindings":[` + s.answers[name] + `]}}`))}, nil
	}))))
}

func queryName(query string) string {
	switch {
	case strings.Contains(query, "wdt:P279*"):
		return "classes"
	case strings.Contains(query, "skos:altLabel"):
		return "names"
	case strings.Contains(query, "wdt:P424"):
		return "languages"
	case strings.Contains(query, "pq:P453"):
		return "played"
	case strings.Contains(query, "wdt:P1441"):
		return "characters"
	case strings.Contains(query, "?up"):
		return "relations"
	case strings.Contains(query, "MIN(YEAR"):
		return "titles"
	case strings.Contains(query, "wdt:P8345"):
		return "series"
	default:
		return "films"
	}
}

func entity(id string) string {
	return `{"type":"uri","value":"http://www.wikidata.org/entity/` + id + `"}`
}

func literal(value string) string {
	return `{"type":"literal","value":"` + value + `"}`
}

func englishName(id, name string) string {
	return `{"item":` + entity(id) + `,"label":{"type":"literal","xml:lang":"en","value":"` + name + `"}}`
}

func role(film, character string) string {
	return `{"item":` + entity(film) + `,"character":` + entity(character) + `,"class":` + entity("Q95074") + `,"links":` + literal("3") + `}`
}

func listed(id, links, name string) string {
	return `{"item":` + entity(id) + `,"links":` + literal(links) + `,"english":{"type":"literal","xml:lang":"en","value":"` + name + `"}}`
}

func TestFilmsList_ListsFilmsInTenPartsAndSeriesOnceEach(t *testing.T) {
	// given a film that is found again in every part, and a series
	stub := &wikidataStub{answers: map[string]string{
		"films":  listed("Q83495", "90", "The Matrix"),
		"series": listed("Q24856", "40", "The Matrix film series"),
	}}

	// when
	got, err := stub.engine().List(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, 10, countOf(stub.asked, "films"))
	assert.Equal(t, 1, countOf(stub.asked, "series"))
	assert.Equal(t, []spec.ExternalListing{
		{Kind: model.ExternalKindFilm, ExternalID: "Q83495", Title: "The Matrix", TitleEn: "The Matrix", Popularity: 90},
		{Kind: model.ExternalKindFilm, ExternalID: "Q24856", Title: "The Matrix film series", TitleEn: "The Matrix film series", Popularity: 40},
	}, got)
}

func TestFilmsFetch_PutsTheRolesPlayedFirstAndEachCharacterOnce(t *testing.T) {
	// given Neo is both a role played in the film and a listed character of it
	stub := &wikidataStub{answers: map[string]string{
		"titles":     `{"item":` + entity("Q83495") + `,"links":` + literal("90") + `,"start":` + literal("1999") + `}`,
		"classes":    `{"class":` + entity("Q95074") + `}`,
		"played":     role("Q83495", "Q1"),
		"characters": role("Q83495", "Q2") + `,` + role("Q83495", "Q1"),
		"names":      englishName("Q83495", "The Matrix") + `,` + englishName("Q1", "Neo") + `,` + englishName("Q2", "Trinity"),
	}}

	// when
	got, err := stub.engine().Fetch(t.Context(), model.ExternalKindFilm, []string{"Q83495"})

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 1999, got[0].StartYear)
	assert.Equal(t, []spec.ExternalCharacter{
		{Source: "wikidata", SourceID: "Q1", Name: "Neo", Aliases: []string{}},
		{Source: "wikidata", SourceID: "Q2", Name: "Trinity", Aliases: []string{}},
	}, got[0].Characters)
}

func TestFilmsFetch_KeepsAFilmWithNoRolesRecorded(t *testing.T) {
	// given
	stub := &wikidataStub{answers: map[string]string{
		"titles": `{"item":` + entity("Q83495") + `,"links":` + literal("90") + `}`,
		"names":  englishName("Q83495", "The Matrix"),
	}}

	// when
	got, err := stub.engine().Fetch(t.Context(), model.ExternalKindFilm, []string{"Q83495"})

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].Characters)
}

func TestFilmsFetch_SendsNothingWhenNoIDIsAWikidataItem(t *testing.T) {
	// given
	stub := &wikidataStub{answers: map[string]string{}}

	// when
	got, err := stub.engine().Fetch(t.Context(), model.ExternalKindFilm, []string{"603", ""})

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, stub.asked)
}

func countOf(asked []string, name string) int {
	return len(slices.DeleteFunc(slices.Clone(asked), func(query string) bool { return query != name }))
}
