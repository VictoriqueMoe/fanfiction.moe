package tv

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	roundTripFunc func(req *http.Request) (*http.Response, error)

	tvmazeStub struct {
		mu          sync.Mutex
		answers     map[string]string
		refuseFirst bool
		asked       []string
	}
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func (s *tvmazeStub) engine() *Engine {
	return &Engine{tvmaze: newTvmaze(0, httpclient.WithTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		s.mu.Lock()
		defer s.mu.Unlock()

		target := req.URL.Path
		if req.URL.RawQuery != "" {
			target += "?" + req.URL.RawQuery
		}

		refuse := s.refuseFirst && len(s.asked) == 0
		s.asked = append(s.asked, target)

		if refuse {
			return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": []string{"1"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}

		answer, ok := s.answers[target]
		if !ok {
			return &http.Response{StatusCode: http.StatusNotFound, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		}

		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(answer))}, nil
	})))}
}

const (
	embedQuery = "?embed%5B%5D=cast&embed%5B%5D=akas"
)

func TestTVList_ReadsEveryPageAndKeepsOnlyScriptedAndAnimatedShowsThatAreNotAnime(t *testing.T) {
	// given two pages with a reality show, an anime by genre and a Japanese cartoon among them
	stub := &tvmazeStub{answers: map[string]string{
		"/shows?page=0": `[
			{"id":82,"name":"Game of Thrones","type":"Scripted","language":"English","genres":["Drama"],"status":"Ended","premiered":"2011-04-17","weight":100},
			{"id":83,"name":"Love Island","type":"Reality","language":"English","genres":[],"status":"Running","premiered":"2015-06-07","weight":95},
			{"id":919,"name":"Attack on Titan","type":"Animation","language":"Japanese","genres":["Anime","Action"],"status":"Ended","premiered":"2013-04-07","weight":99}
		]`,
		"/shows?page=1": `[
			{"id":500,"name":"Sazae-san","type":"Animation","language":"Japanese","genres":["Family"],"status":"Running","premiered":"1969-10-05","weight":40},
			{"id":501,"name":"Bluey","type":"Animation","language":"English","genres":["Children"],"status":"Running","premiered":null,"weight":90},
			{"id":502,"name":"  ","type":"Scripted","language":null,"genres":[],"status":"Ended","premiered":null,"weight":1}
		]`,
	}}

	// when
	got, err := stub.engine().List(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalListing{
		{Kind: model.ExternalKindTV, ExternalID: "82", Title: "Game of Thrones", Popularity: 100, StartYear: 2011},
		{Kind: model.ExternalKindTV, ExternalID: "501", Title: "Bluey", Popularity: 90, Airing: true},
	}, got)
	assert.Equal(t, []string{"/shows?page=0", "/shows?page=1", "/shows?page=2"}, stub.asked)
}

func TestTVList_WaitsOutARateLimitAndCarriesOn(t *testing.T) {
	// given TVmaze refuses the first page once
	stub := &tvmazeStub{refuseFirst: true, answers: map[string]string{
		"/shows?page=0": `[{"id":82,"name":"Game of Thrones","type":"Scripted","language":"English","genres":[],"status":"Ended","premiered":"2011-04-17","weight":100}]`,
	}}

	// when
	got, err := stub.engine().List(t.Context())

	// then the refused page was asked again and the list is whole
	require.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, []string{"/shows?page=0", "/shows?page=0", "/shows?page=1"}, stub.asked)
}

func TestTVFetch_BuildsAShowWithItsCastAndOtherNames(t *testing.T) {
	// given a character played twice, and a talk show style entry playing themselves
	stub := &tvmazeStub{answers: map[string]string{
		"/shows/82" + embedQuery: `{"id":82,"name":"Game of Thrones","type":"Scripted","language":"English","genres":[],"status":"Running","premiered":"2011-04-17","weight":100,
			"_embedded":{
				"cast":[
					{"character":{"id":1,"name":" Daenerys Targaryen "},"self":false},
					{"character":{"id":1,"name":"Daenerys Targaryen"},"self":false},
					{"character":{"id":2,"name":"Himself"},"self":true}
				],
				"akas":[{"name":"Taht Oyunları"},{"name":"game of thrones"},{"name":"Taht Oyunları"}]
			}}`,
	}}

	// when
	got, err := stub.engine().Fetch(t.Context(), model.ExternalKindTV, []string{"82", "not a number"})

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalEntry{{
		ExternalListing: spec.ExternalListing{Kind: model.ExternalKindTV, ExternalID: "82", Title: "Game of Thrones", Popularity: 100, StartYear: 2011, Airing: true},
		Synonyms:        []string{"Taht Oyunları"},
		Characters:      []spec.ExternalCharacter{{Source: "tvmaze", SourceID: "1", Name: "Daenerys Targaryen", Aliases: []string{}}},
	}}, got)
	assert.Len(t, stub.asked, 1)
}

func TestTVFetch_LeavesOutAShowTVmazeNoLongerHas(t *testing.T) {
	// given
	stub := &tvmazeStub{answers: map[string]string{}}

	// when
	got, err := stub.engine().Fetch(t.Context(), model.ExternalKindTV, []string{"82"})

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestTVFetchCharacters_TakesEachCharactersPicture(t *testing.T) {
	// given one character with a picture and one with none
	stub := &tvmazeStub{answers: map[string]string{
		"/characters/1": `{"id":1,"name":"Daenerys Targaryen","image":{"medium":"https://static.tvmaze.com/medium.jpg","original":"https://static.tvmaze.com/original.jpg"}}`,
		"/characters/2": `{"id":2,"name":"A Guard","image":null}`,
	}}

	// when
	got, err := stub.engine().FetchCharacters(t.Context(), []string{"1", "2", "Q5", "3"})

	// then the unknown character is left out and nothing is asked about an ID that is not TVmaze's
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalCharacterDetails{
		{SourceID: "1", ImageURL: "https://static.tvmaze.com/medium.jpg"},
		{SourceID: "2"},
	}, got)
	assert.Equal(t, []string{"/characters/1", "/characters/2", "/characters/3"}, stub.asked)
}
