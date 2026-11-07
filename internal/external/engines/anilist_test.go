package engines

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	roundTripFunc func(req *http.Request) (*http.Response, error)
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func anilistAnswering(status int, header http.Header, body string) *anilist {
	return &anilist{client: httpclient.New(time.Second, httpclient.WithTransport(roundTripFunc(func(*http.Request) (*http.Response, error) {
		if header == nil {
			header = make(http.Header)
		}

		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})))}
}

func TestAnilist_LeavesAGapBetweenRequests(t *testing.T) {
	// given a request was just made
	client := anilistAnswering(http.StatusOK, nil, `{"data":{"Page":{"media":[]}}}`)
	client.gap = 50 * time.Millisecond
	_, err := client.Fetch(context.Background(), model.ExternalKindAnime, []string{"1"})
	require.NoError(t, err)

	// when another one follows straight away
	started := time.Now()
	_, err = client.Fetch(context.Background(), model.ExternalKindAnime, []string{"2"})

	// then it waited for the gap
	require.NoError(t, err)
	assert.GreaterOrEqual(t, time.Since(started), 50*time.Millisecond)
}

func TestAnilist_SaysHowLongItAsksUsToWait(t *testing.T) {
	// given
	client := anilistAnswering(http.StatusTooManyRequests, http.Header{"Retry-After": []string{"29"}}, "")

	// when
	_, err := client.Fetch(context.Background(), model.ExternalKindAnime, []string{"1"})

	// then
	limited, ok := errors.AsType[*engine.RateLimitedError](err)
	require.True(t, ok)
	assert.Equal(t, 30*time.Second, limited.RetryAfter)
}

func TestAnilist_HoldsTheNextRequestForAsLongAsItAsks(t *testing.T) {
	// given
	client := anilistAnswering(http.StatusTooManyRequests, http.Header{"Retry-After": []string{"29"}}, "")
	rateLimited := testutil.ToFloat64(sourceRequests.WithLabelValues(anilistSource, outcomeRateLimited))

	// when
	asked := time.Now()
	_, err := client.Fetch(context.Background(), model.ExternalKindAnime, []string{"1"})

	// then the next request waits the 30 seconds out, and the refusal is counted
	require.Error(t, err)
	assert.False(t, client.next.Before(asked.Add(30*time.Second)))
	assert.Equal(t, rateLimited+1, testutil.ToFloat64(sourceRequests.WithLabelValues(anilistSource, outcomeRateLimited)))
}

func TestAnilistFetch_FollowsEveryPageOfTheCast(t *testing.T) {
	// given a title whose cast runs over two pages
	pages := map[string]string{
		"first":  `{"data":{"Page":{"media":[{"idMal":7,"type":"ANIME","title":{"romaji":"Umineko no Naku Koro ni"},"characters":{"pageInfo":{"hasNextPage":true},"edges":[{"node":{"id":1,"name":{"full":"Battler Ushiromiya"}}}]}}]}}}`,
		"second": `{"data":{"Media":{"characters":{"pageInfo":{"hasNextPage":false},"edges":[{"node":{"id":2,"name":{"full":"Featherine Augustus Aurora"}}}]}}}}`,
	}
	client := &anilist{client: httpclient.New(time.Second, httpclient.WithTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}

		answer := pages["first"]
		if strings.Contains(string(body), `"page":2`) {
			answer = pages["second"]
		}

		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(answer))}, nil
	})))}

	// when
	got, err := client.Fetch(context.Background(), model.ExternalKindAnime, []string{"7"})

	// then both pages are in
	require.NoError(t, err)
	require.Len(t, got, 1)
	names := make([]string, 0, len(got[0].Characters))
	for _, character := range got[0].Characters {
		names = append(names, character.Name)
	}
	assert.Equal(t, []string{"Battler Ushiromiya", "Featherine Augustus Aurora"}, names)
}

func TestToEntries_FollowsTheFranchiseButNotIntoAnotherSeries(t *testing.T) {
	// given Umineko's anime as AniList relates it: its manga, its specials, and Higurashi as its parent
	raw := `[{
		"idMal": 4896, "type": "ANIME", "title": {"romaji": "Umineko no Naku Koro ni"},
		"relations": {"edges": [
			{"relationType": "ALTERNATIVE", "node": {"idMal": 3749, "type": "MANGA", "title": {"romaji": "Umineko no Naku Koro ni Episode 1"}}},
			{"relationType": "SIDE_STORY", "node": {"idMal": 7568, "type": "ANIME", "title": {"romaji": "Umineko no Naku Koro ni Specials"}}},
			{"relationType": "PARENT", "node": {"idMal": 934, "type": "ANIME", "title": {"romaji": "Higurashi no Naku Koro ni"}}},
			{"relationType": "CHARACTER", "node": {"idMal": 1, "type": "ANIME", "title": {"romaji": "Somewhere Else"}}},
			{"relationType": "ALTERNATIVE", "node": {"idMal": null, "type": "MANGA", "title": {"romaji": "Not on MAL"}}}
		]}
	}]`
	var media []anilistMedia
	require.NoError(t, json.Unmarshal([]byte(raw), &media))

	// when
	got := toEntries(media)

	// then the manga and specials come along, Higurashi does not, and Higurashi is not its parent either
	require.Len(t, got, 1)
	related := make([]model.ExternalRef, 0, len(got[0].Related))
	for _, listing := range got[0].Related {
		related = append(related, listing.ExternalRef)
	}
	assert.Equal(t, []model.ExternalRef{
		{Kind: model.ExternalKindManga, ExternalID: "3749"},
		{Kind: model.ExternalKindAnime, ExternalID: "7568"},
	}, related)
	assert.Nil(t, got[0].Parent)
}

func TestToEntries_PrefersTheSourceAsParentAndKeepsCharacterNames(t *testing.T) {
	// given season 2 lists a sequel, its prequel and its source manga
	raw := `[{
		"idMal": 25777, "type": "ANIME", "popularity": 3000, "status": "FINISHED",
		"startDate": {"year": 2017},
		"title": {"romaji": "Shingeki no Kyojin Season 2", "english": "Attack on Titan Season 2", "native": "進撃の巨人 Season2"},
		"synonyms": ["AoT S2"],
		"relations": {"edges": [
			{"relationType": "SEQUEL", "node": {"idMal": 35760, "type": "ANIME", "title": {"romaji": "Season 3"}, "startDate": {"year": 2018}}},
			{"relationType": "PREQUEL", "node": {"idMal": 16498, "type": "ANIME", "title": {"romaji": "Shingeki no Kyojin"}, "startDate": {"year": 2013}}},
			{"relationType": "SOURCE", "node": {"idMal": 23390, "type": "MANGA", "title": {"romaji": "Shingeki no Kyojin", "english": "Attack on Titan"}, "startDate": {"year": 2009}}}
		]},
		"characters": {"edges": [
			{"node": {"id": 40882, "name": {"full": "Eren  Yeager", "native": "エレン・イェーガー", "alternative": ["Eren Jaeger", "eren yeager", ""]}}},
			{"node": {"id": 1, "name": {"full": " ", "native": "", "alternative": []}}}
		]}
	}, {"idMal": null, "type": "ANIME", "title": {"romaji": "Not on MAL"}}]`
	var media []anilistMedia
	require.NoError(t, json.Unmarshal([]byte(raw), &media))

	// when
	got := toEntries(media)

	// then
	require.Len(t, got, 1)
	assert.Equal(t, model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "25777"}, got[0].ExternalRef)
	require.NotNil(t, got[0].Parent)
	assert.Equal(t, model.ExternalRef{Kind: model.ExternalKindManga, ExternalID: "23390"}, got[0].Parent.ExternalRef)
	assert.Equal(t, "Attack on Titan", got[0].Parent.TitleEn)
	assert.Equal(t, []spec.ExternalCharacter{
		{Source: "anilist", SourceID: "40882", Name: "Eren Yeager", Aliases: []string{"エレン・イェーガー", "Eren Jaeger"}},
	}, got[0].Characters)
}
