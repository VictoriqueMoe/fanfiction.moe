package games

import (
	"io"
	"net/http"
	"net/url"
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
	case strings.Contains(query, "wdt:P1441"):
		return "characters"
	case strings.Contains(query, "?up"):
		return "relations"
	case strings.Contains(query, "MIN(YEAR"):
		return "titles"
	case strings.Contains(query, "?part wdt:P31"):
		return "series"
	default:
		return "games"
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

func listed(id, links, name string) string {
	return `{"item":` + entity(id) + `,"links":` + literal(links) + `,"english":{"type":"literal","xml:lang":"en","value":"` + name + `"}}`
}

func TestGamesList_ListsGamesInTenPartsAndSeriesOnceEach(t *testing.T) {
	// given a game that is found again in every part, and a series
	stub := &wikidataStub{answers: map[string]string{
		"games":  listed("Q21039924", "57", "Undertale"),
		"series": listed("Q7058673", "40", "Final Fantasy"),
	}}

	// when
	got, err := stub.engine().List(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalListing{
		{Kind: model.ExternalKindGame, ExternalID: "Q21039924", Title: "Undertale", TitleEn: "Undertale", Popularity: 57},
		{Kind: model.ExternalKindGame, ExternalID: "Q7058673", Title: "Final Fantasy", TitleEn: "Final Fantasy", Popularity: 40},
	}, got)
	assert.Len(t, stub.asked, 11)
}

func TestGamesFetch_BuildsEachGameWithItsCharacters(t *testing.T) {
	// given
	stub := &wikidataStub{answers: map[string]string{
		"titles":     `{"item":` + entity("Q21039924") + `,"links":` + literal("57") + `,"start":` + literal("2015") + `}`,
		"classes":    `{"class":` + entity("Q95074") + `}`,
		"characters": `{"item":` + entity("Q21039924") + `,"character":` + entity("Q1") + `,"class":` + entity("Q95074") + `,"links":` + literal("3") + `}`,
		"names":      englishName("Q21039924", "Undertale") + `,` + englishName("Q1", "Sans"),
	}}

	// when
	got, err := stub.engine().Fetch(t.Context(), model.ExternalKindGame, []string{"Q21039924"})

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 2015, got[0].StartYear)
	assert.Equal(t, []spec.ExternalCharacter{{Source: "wikidata", SourceID: "Q1", Name: "Sans", Aliases: []string{}}}, got[0].Characters)
}

func TestGamesFetch_SendsNothingWhenNoIDIsAWikidataItem(t *testing.T) {
	// given
	stub := &wikidataStub{answers: map[string]string{}}

	// when
	got, err := stub.engine().Fetch(t.Context(), model.ExternalKindGame, []string{"genshin-impact", ""})

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, stub.asked)
}
