package comics

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/external/wikidata"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	roundTripFunc func(req *http.Request) (*http.Response, error)

	sourcesStub struct {
		mu         sync.Mutex
		sparql     map[string]string
		vine       string
		vineStatus int
		noKey      bool
		asked      []string
		vineAsked  []*url.URL
	}
)

const (
	testKey = "the-secret-key"
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func (s *sourcesStub) answer(req *http.Request) (*http.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.URL.Host == "comicvine.gamespot.com" {
		s.vineAsked = append(s.vineAsked, req.URL)

		status := s.vineStatus
		if status == 0 {
			status = http.StatusOK
		}

		return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(s.vine))}, nil
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	form, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, err
	}

	name := queryName(form.Get("query"))
	s.asked = append(s.asked, name)

	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"results":{"bindings":[` + s.sparql[name] + `]}}`))}, nil
}

func (s *sourcesStub) engine(t *testing.T) *Engine {
	t.Helper()

	key := testKey
	if s.noKey {
		key = ""
	}

	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingComicVineAPIKey).Return(key).Maybe()

	transport := httpclient.WithTransport(roundTripFunc(s.answer))

	engine := New(wikidata.New(0, transport), settingsSvc)
	engine.vine = newComicVine(settingsSvc, 0, transport)

	return engine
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
	case strings.Contains(query, "?vine"):
		return "heroes"
	case strings.Contains(query, "wdt:P5905 ?code"):
		return "vine ids"
	default:
		return "comic titles"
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

func title(id, links string) string {
	return `{"item":` + entity(id) + `,"links":` + literal(links) + `}`
}

func englishName(id, name string) string {
	return `{"item":` + entity(id) + `,"label":` + label("en", name) + `}`
}

func vineID(item, id string) string {
	return `{"item":` + entity(item) + `,"code":` + literal(id) + `}`
}

func TestComicsFetch_TakesACharactersCastFromComicVine(t *testing.T) {
	// given Spider-Man, whose friends and enemies overlap
	stub := &sourcesStub{
		sparql: map[string]string{
			"titles":   title("Q79037", "128"),
			"names":    englishName("Q79037", "Spider-Man"),
			"vine ids": vineID("Q79037", "4005-1443"),
		},
		vine: `{"error":"OK","status_code":1,"results":{"name":"Spider-Man","aliases":"Spidey\r\nWeb-Head\n","character_friends":[{"id":2,"name":"Mary Jane Watson"}],"character_enemies":[{"id":3,"name":"Green Goblin"},{"id":2,"name":"Mary Jane Watson"}]}}`,
	}

	// when
	got, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComicCharacter, []string{"Q79037"})

	// then he is in his own cast, each character once, and a character has no relations to ask for
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []spec.ExternalCharacter{
		{Source: "comicvine", SourceID: "1443", Name: "Spider-Man", Aliases: []string{"Spidey", "Web-Head"}},
		{Source: "comicvine", SourceID: "2", Name: "Mary Jane Watson", Aliases: []string{}},
		{Source: "comicvine", SourceID: "3", Name: "Green Goblin", Aliases: []string{}},
	}, got[0].Characters)
	assert.NotContains(t, stub.asked, "relations")
	require.Len(t, stub.vineAsked, 1)
	assert.Equal(t, "/api/character/4005-1443/", stub.vineAsked[0].Path)
	assert.Equal(t, testKey, stub.vineAsked[0].Query().Get("api_key"))
	assert.Equal(t, "json", stub.vineAsked[0].Query().Get("format"))
}

func TestComicsFetch_TakesATeamsMembers(t *testing.T) {
	// given
	stub := &sourcesStub{
		sparql: map[string]string{
			"titles":   title("Q128452", "72"),
			"names":    englishName("Q128452", "X-Men"),
			"vine ids": vineID("Q128452", "4060-3173"),
		},
		vine: `{"error":"OK","status_code":1,"results":{"characters":[{"id":7,"name":"Wolverine"}]}}`,
	}

	// when
	got, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComicCharacter, []string{"Q128452"})

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []spec.ExternalCharacter{{Source: "comicvine", SourceID: "7", Name: "Wolverine", Aliases: []string{}}}, got[0].Characters)
	assert.Equal(t, "/api/team/4060-3173/", stub.vineAsked[0].Path)
}

func TestComicsFetch_TakesAVolumesCharacters(t *testing.T) {
	// given
	stub := &sourcesStub{
		sparql: map[string]string{
			"titles":   title("Q827099", "32"),
			"names":    englishName("Q827099", "The Sandman"),
			"vine ids": vineID("Q827099", "4050-18183"),
		},
		vine: `{"error":"OK","status_code":1,"results":{"characters":[{"id":9,"name":"Dream","count":"75"}]}}`,
	}

	// when
	got, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComic, []string{"Q827099"})

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []spec.ExternalCharacter{{Source: "comicvine", SourceID: "9", Name: "Dream", Aliases: []string{}}}, got[0].Characters)
	assert.Equal(t, "/api/volume/4050-18183/", stub.vineAsked[0].Path)
	assert.Equal(t, "characters", stub.vineAsked[0].Query().Get("field_list"))
}

func TestComicsFetch_KeepsTheEntryWhenComicVineAnswersOKWithNothing(t *testing.T) {
	// given Comic Vine says OK but has no results for the record
	stub := &sourcesStub{
		sparql: map[string]string{
			"titles":   title("Q827099", "32"),
			"names":    englishName("Q827099", "The Sandman"),
			"vine ids": vineID("Q827099", "4050-18183"),
		},
		vine: `{"error":"OK","status_code":1,"results":[],"version":"1.0"}`,
	}

	// when
	got, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComic, []string{"Q827099"})

	// then the title is still saved, so it cannot hold up its batch for ever
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].Characters)
}

func TestComicsFetch_KeepsWikidatasCastForATitleWithNoComicVineID(t *testing.T) {
	// given
	stub := &sourcesStub{sparql: map[string]string{
		"titles":     title("Q3790673", "14"),
		"classes":    `{"class":` + entity("Q15632617") + `}`,
		"characters": `{"item":` + entity("Q3790673") + `,"character":` + entity("Q1") + `,"class":` + entity("Q15632617") + `,"links":` + literal("2") + `}`,
		"names":      englishName("Q3790673", "Saga") + `,` + englishName("Q1", "Alana"),
	}}

	// when
	got, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComic, []string{"Q3790673"})

	// then Comic Vine is left alone, and a title does ask for its relations
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []spec.ExternalCharacter{{Source: "wikidata", SourceID: "Q1", Name: "Alana", Aliases: []string{}}}, got[0].Characters)
	assert.Empty(t, stub.vineAsked)
	assert.Contains(t, stub.asked, "relations")
}

func TestComicsFetch_IgnoresAComicVineIDThatIsNotACharacterTeamOrVolume(t *testing.T) {
	// given an ID for a story arc
	stub := &sourcesStub{sparql: map[string]string{
		"titles":   title("Q166233", "20"),
		"names":    englishName("Q166233", "Hush"),
		"vine ids": vineID("Q166233", "4045-55"),
	}}

	// when
	_, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComic, []string{"Q166233"})

	// then
	require.NoError(t, err)
	assert.Empty(t, stub.vineAsked)
}

func TestComicsFetch_KeepsTheEntryWhenComicVineNoLongerHasTheRecord(t *testing.T) {
	// given
	stub := &sourcesStub{
		sparql: map[string]string{
			"titles":   title("Q79037", "128"),
			"names":    englishName("Q79037", "Spider-Man"),
			"vine ids": vineID("Q79037", "4005-1443"),
		},
		vine: `{"error":"Object Not Found","status_code":101,"results":[]}`,
	}

	// when
	got, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComicCharacter, []string{"Q79037"})

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].Characters)
}

func TestComicsFetch_ReportsComicVinesRateLimitSoTheBatchIsTriedAgain(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{name: "by its own status code", status: 420, body: ""},
		{name: "in the answer", status: http.StatusOK, body: `{"error":"Rate limit exceeded","status_code":107,"results":[]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			stub := &sourcesStub{
				sparql: map[string]string{
					"titles":   title("Q79037", "128"),
					"names":    englishName("Q79037", "Spider-Man"),
					"vine ids": vineID("Q79037", "4005-1443"),
				},
				vine:       tt.body,
				vineStatus: tt.status,
			}

			// when
			got, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComicCharacter, []string{"Q79037"})

			// then
			_, limited := errors.AsType[*engine.RateLimitedError](err)
			assert.True(t, limited)
			assert.Nil(t, got)
		})
	}
}

func TestComicsFetch_ReportsARefusedRequestWithoutTheKey(t *testing.T) {
	// given
	stub := &sourcesStub{
		sparql: map[string]string{
			"titles":   title("Q79037", "128"),
			"names":    englishName("Q79037", "Spider-Man"),
			"vine ids": vineID("Q79037", "4005-1443"),
		},
		vine: `{"error":"Invalid API Key","status_code":100,"results":[]}`,
	}

	// when
	_, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComicCharacter, []string{"Q79037"})

	// then
	require.ErrorIs(t, err, errVineRefused)
	require.ErrorIs(t, err, engine.ErrUnavailable)
	assert.NotContains(t, err.Error(), testKey)
}

func TestComicsFetch_FailsWithoutAKeySoNothingIsSavedWithoutItsCast(t *testing.T) {
	// given
	stub := &sourcesStub{noKey: true, sparql: map[string]string{
		"titles":   title("Q79037", "128"),
		"names":    englishName("Q79037", "Spider-Man"),
		"vine ids": vineID("Q79037", "4005-1443"),
	}}

	// when
	got, err := stub.engine(t).Fetch(t.Context(), model.ExternalKindComicCharacter, []string{"Q79037"})

	// then
	require.ErrorIs(t, err, errVineNoKey)
	require.ErrorIs(t, err, engine.ErrUnavailable)
	assert.Nil(t, got)
	assert.Empty(t, stub.vineAsked)
}

func TestComicsList_ListsNothingUntilAKeyIsSet(t *testing.T) {
	// given
	stub := &sourcesStub{noKey: true, sparql: map[string]string{}}

	// when
	got, err := stub.engine(t).List(t.Context())

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, stub.asked)
}

func TestComicsList_GivesACharacterOrTeamTheNameOverATitleAndKeepsOneOfEach(t *testing.T) {
	// given Batman the character and Batman the series, and two characters called Spider-Man
	stub := &sourcesStub{sparql: map[string]string{
		"heroes": strings.Join([]string{
			`{"item":` + entity("Q2695156") + `,"links":` + literal("115") + `,"english":` + label("en", "Batman") + `}`,
			`{"item":` + entity("Q48732969") + `,"links":` + literal("10") + `,"english":` + label("en", "Spider-Man") + `}`,
			`{"item":` + entity("Q79037") + `,"links":` + literal("128") + `,"english":` + label("en", "Spider-Man") + `}`,
		}, ","),
		"comic titles": strings.Join([]string{
			`{"item":` + entity("Q2633138") + `,"links":` + literal("15") + `,"english":` + label("en", "batman") + `}`,
			`{"item":` + entity("Q3790673") + `,"links":` + literal("14") + `,"english":` + label("en", "Saga") + `}`,
		}, ","),
	}}

	// when
	got, err := stub.engine(t).List(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalListing{
		{Kind: model.ExternalKindComicCharacter, ExternalID: "Q79037", Title: "Spider-Man", TitleEn: "Spider-Man", Popularity: 128},
		{Kind: model.ExternalKindComicCharacter, ExternalID: "Q2695156", Title: "Batman", TitleEn: "Batman", Popularity: 115},
		{Kind: model.ExternalKindComic, ExternalID: "Q3790673", Title: "Saga", TitleEn: "Saga", Popularity: 14},
	}, got)
}

func TestComicsFetchCharacters_AsksEachSourceAboutItsOwnCharacters(t *testing.T) {
	// given
	stub := &sourcesStub{
		sparql: map[string]string{"character details": `{"item":` + entity("Q1") + `,"description":` + label("en", "a fictional  queen") + `}`},
		vine:   `{"error":"OK","status_code":1,"results":{"deck":" A teenage hero. ","image":{"medium_url":"https://comicvine.example/spidey.jpg"}}}`,
	}

	// when
	got, err := stub.engine(t).FetchCharacters(t.Context(), []string{"Q1", "1443", "not an id"})

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalCharacterDetails{
		{SourceID: "Q1", Description: "a fictional queen"},
		{SourceID: "1443", Description: "A teenage hero.", ImageURL: "https://comicvine.example/spidey.jpg"},
	}, got)
	require.Len(t, stub.vineAsked, 1)
	assert.Equal(t, "/api/character/4005-1443/", stub.vineAsked[0].Path)
}
