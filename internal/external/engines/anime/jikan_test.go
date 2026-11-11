package anime

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	alienStageCast = `{"data":[
		{"character":{"mal_id":256665,"name":"Dewey"},"role":"Supporting"},
		{"character":{"mal_id":229497,"name":"Mizi"},"role":"Main"},
		{"character":{"mal_id":40882,"name":"Yeager, Eren"},"role":"Main"},
		{"character":{"mal_id":256666,"name":"Hyun Woo"},"role":"Supporting"}
	]}`
	alienStageTitle = `{"data":{"title":"Alien Stage","title_english":"Alien Stage","title_japanese":"ALIEN STAGE","title_synonyms":["ALNST"],
		"members":21682,"status":"Finished Airing","rating":"R - 17+ (violence & profanity)","aired":{"prop":{"from":{"year":2022}}},"explicit_genres":[]}}`
)

func jikanAnswering(t *testing.T, address string, answer roundTripFunc) *jikan {
	t.Helper()

	site := settings.NewMockService(t)
	site.EXPECT().Get(mock.Anything, config.SettingJikanURL).Return(address).Maybe()

	return newJikan(site, httpclient.WithTransport(answer))
}

func answering(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestJikanFillCasts_TakesTheCastAniListDoesNotHaveFromMyAnimeList(t *testing.T) {
	// given AniList returned the title with no characters
	var asked []string
	client := jikanAnswering(t, "http://jikan:8080/v4/", func(req *http.Request) (*http.Response, error) {
		asked = append(asked, req.URL.String())

		return answering(http.StatusOK, alienStageCast), nil
	})
	entries := []spec.ExternalEntry{{ExternalListing: spec.ExternalListing{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "55255"}, Title: "Alien Stage"}}}

	// when
	got := client.fillCasts(context.Background(), model.ExternalKindAnime, []string{"55255"}, entries)

	// then the main characters come first, MyAnimeList's "Last, First" names read the right way round
	assert.Equal(t, []string{"http://jikan:8080/v4/anime/55255/characters"}, asked)
	require.Len(t, got, 1)
	assert.Equal(t, []spec.ExternalCharacter{
		{Source: "myanimelist", SourceID: "mal:229497", Name: "Mizi", Aliases: []string{}},
		{Source: "myanimelist", SourceID: "mal:40882", Name: "Eren Yeager", Aliases: []string{}},
		{Source: "myanimelist", SourceID: "mal:256665", Name: "Dewey", Aliases: []string{}},
		{Source: "myanimelist", SourceID: "mal:256666", Name: "Hyun Woo", Aliases: []string{}},
	}, got[0].Characters)
}

func TestJikanFillCasts_AddsATitleAniListDoesNotKnow(t *testing.T) {
	// given AniList returned nothing for Alien Stage
	client := jikanAnswering(t, "http://jikan:8080/v4", func(req *http.Request) (*http.Response, error) {
		if strings.HasSuffix(req.URL.Path, "/characters") {
			return answering(http.StatusOK, alienStageCast), nil
		}

		return answering(http.StatusOK, alienStageTitle), nil
	})

	// when
	got := client.fillCasts(context.Background(), model.ExternalKindAnime, []string{"55255"}, nil)

	// then
	require.Len(t, got, 1)
	assert.Equal(t, spec.ExternalListing{
		ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "55255"},
		Title:       "Alien Stage",
		TitleEn:     "Alien Stage",
		TitleJa:     "ALIEN STAGE",
		Popularity:  21682,
		StartYear:   2022,
	}, got[0].ExternalListing)
	assert.Equal(t, []string{"ALNST"}, got[0].Synonyms)
	assert.Len(t, got[0].Characters, 4)
}

func TestJikanFillCasts_LeavesOutAnAdultTitle(t *testing.T) {
	// given
	client := jikanAnswering(t, "http://jikan:8080/v4", func(*http.Request) (*http.Response, error) {
		return answering(http.StatusOK, `{"data":{"title":"Adult Title","rating":"Rx - Hentai"}}`), nil
	})

	// when
	got := client.fillCasts(context.Background(), model.ExternalKindAnime, []string{"99999"}, nil)

	// then
	assert.Empty(t, got)
}

func TestJikanFillCasts_StopsAskingOnceMyAnimeListRefusesJikan(t *testing.T) {
	// given MyAnimeList answers Jikan's first request with a 405, which Jikan passes on
	asked := 0
	client := jikanAnswering(t, "http://jikan:8080/v4", func(*http.Request) (*http.Response, error) {
		asked++

		return answering(http.StatusMethodNotAllowed, `{"status":405,"type":"BadResponseException"}`), nil
	})
	entries := []spec.ExternalEntry{
		{ExternalListing: spec.ExternalListing{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "1"}, Title: "One"}},
		{ExternalListing: spec.ExternalListing{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "2"}, Title: "Two"}},
	}

	// when
	got := client.fillCasts(context.Background(), model.ExternalKindAnime, []string{"1", "2"}, entries)

	// then the second title is not asked for, and AniList's titles are kept as they were
	assert.Equal(t, 1, asked)
	assert.Equal(t, entries, got)
}

func TestJikanFillCasts_DoesNothingWithoutAnAddress(t *testing.T) {
	// given
	client := jikanAnswering(t, "", func(*http.Request) (*http.Response, error) {
		t.Fatal("asked Jikan with no address set")

		return nil, nil
	})

	// when
	got := client.fillCasts(context.Background(), model.ExternalKindAnime, []string{"55255"}, nil)

	// then
	assert.Empty(t, got)
}

func TestJikanCharacterDetails_OnlyLooksUpMyAnimeListCharacters(t *testing.T) {
	// given one MyAnimeList character among AniList ones
	var asked []string
	client := jikanAnswering(t, "http://jikan:8080/v4", func(req *http.Request) (*http.Response, error) {
		asked = append(asked, req.URL.Path)

		return answering(http.StatusOK, `{"data":{"about":"Age: 15\nHeight: 170 cm -&gt; 183 cm\n\nA member of the Survey Corps.\n\n\n\nNo voice actors have been added to this character. Help improve our database by searching for a voice actor, and adding this character to their roles .","images":{"jpg":{"image_url":"https://cdn.myanimelist.net/images/characters/10/216895.jpg"}}}}`), nil
	})

	// when
	got, err := client.characterDetails(context.Background(), []string{"40882", "mal:40882", "mal:nope"})

	// then MyAnimeList's request for voice actors is left out
	require.NoError(t, err)
	assert.Equal(t, []string{"/v4/characters/40882"}, asked)
	assert.Equal(t, []spec.ExternalCharacterDetails{{
		SourceID: "mal:40882",
		About:    "<p>Age: 15<br>Height: 170 cm -&gt; 183 cm</p>\n<p>A member of the Survey Corps.</p>\n",
		ImageURL: "https://cdn.myanimelist.net/images/characters/10/216895.jpg",
	}}, got)
}
