package feed

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engine"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/settings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	roundTripFunc func(req *http.Request) (*http.Response, error)
)

const (
	feedHost     = "https://feeds.test"
	bingShaped   = `{"creationTime":"2026-08-20","prefixes":[{"ipv4Prefix":"52.167.144.0/24"},{"ipv4Prefix":"157.55.39.0/24"}]}`
	googleShaped = `{"creationTime":"2026-08-20","prefixes":[{"ipv6Prefix":"2001:4860:4801:10::/64"},{"ipv4Prefix":"66.249.64.0/27"}]}`
)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func feeds() http.RoundTripper {
	bodies := map[string]string{
		"/bing":   bingShaped,
		"/google": googleShaped,
		"/html":   "<html>nope</html>",
		"/empty":  `{"creationTime":"x","prefixes":[]}`,
	}

	return roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body, ok := bodies[req.URL.Path]
		if !ok {
			return &http.Response{StatusCode: http.StatusInternalServerError, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
		}

		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
}

func newService(t *testing.T, sources string) (*Service, *settings.MockService) {
	t.Helper()

	settingsSvc := settings.NewMockService(t)
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingCrawlerFeeds).Return(sources).Maybe()

	svc := New(settingsSvc, cache.NewManager(engines.NewInMemory(0)))
	svc.client = httpclient.New(fetchTimeout, httpclient.WithTransport(feeds()))

	return svc, settingsSvc
}

func TestParseSources(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []Source
	}{
		{
			name: "one entry per line",
			raw:  "microsoft=https://www.bing.com/toolbox/bingbot.json\ngoogle=https://example.com/googlebot.json",
			want: []Source{
				{Name: "microsoft", URL: "https://www.bing.com/toolbox/bingbot.json"},
				{Name: "google", URL: "https://example.com/googlebot.json"},
			},
		},
		{
			name: "a comma in a query string is part of the url, not a separator",
			raw:  "mine=https://example.com/ranges.json?ids=1,2",
			want: []Source{
				{Name: "mine", URL: "https://example.com/ranges.json?ids=1,2"},
			},
		},
		{
			name: "an equals in a query string survives, because only the first one splits",
			raw:  "mine=https://example.com/r.json?a=b&c=d",
			want: []Source{
				{Name: "mine", URL: "https://example.com/r.json?a=b&c=d"},
			},
		},
		{
			name: "plain http is refused, because an allowlist fetched in the clear can be tampered with",
			raw:  "insecure=http://example.com/ranges.json",
			want: nil,
		},
		{
			name: "an entry with no name is skipped",
			raw:  "=https://example.com/ranges.json",
			want: nil,
		},
		{
			name: "an entry with no url is skipped",
			raw:  "microsoft",
			want: nil,
		},
		{
			name: "blank lines are ignored",
			raw:  "\n\n  \n",
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given a setting value

			// when
			got := parseSources(tc.raw)

			// then
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRefresh_MergesEveryFeed(t *testing.T) {
	// given two feeds in the published format, one v4 only and one mixed
	svc, _ := newService(t, "microsoft="+feedHost+"/bing\ngoogle="+feedHost+"/google")

	// when
	count, err := svc.Refresh(context.Background())

	// then every range from both feeds is held
	require.NoError(t, err)
	assert.Equal(t, 4, count)
	assert.Len(t, ranges(t, svc), 4)
}

func TestRefresh_ParsesBothPrefixKeys(t *testing.T) {
	// given google's feed, which publishes mostly ipv6
	svc, _ := newService(t, "google="+feedHost+"/google")

	// when
	_, err := svc.Refresh(context.Background())
	require.NoError(t, err)

	// then the ipv6Prefix entry survives, not just the ipv4Prefix one
	assert.True(t, containsAddr(ranges(t, svc), "2001:4860:4801:10::1"))
	assert.True(t, containsAddr(ranges(t, svc), "66.249.64.5"))
}

func TestRefresh_KeepsWorkingWhenOneFeedIsDown(t *testing.T) {
	// given one healthy feed and one that errors
	svc, _ := newService(t, "good="+feedHost+"/bing\nbad="+feedHost+"/missing")

	// when
	count, err := svc.Refresh(context.Background())

	// then a single broken feed must not discard the ranges from the others
	require.NoError(t, err)
	assert.Equal(t, 2, count)
}

func TestRefresh_ErrorsWhenEveryFeedFails(t *testing.T) {
	// given
	svc, _ := newService(t, "bad="+feedHost+"/missing")

	// when
	_, err := svc.Refresh(context.Background())

	// then the job reports it rather than silently emptying the allowlist
	require.Error(t, err)
}

func TestRefresh_KeepsTheOldRangesWhenEverythingFails(t *testing.T) {
	// given ranges loaded successfully once
	svc, settingsSvc := newService(t, "good="+feedHost+"/bing")
	_, err := svc.Refresh(context.Background())
	require.NoError(t, err)

	// when every feed later fails
	settingsSvc.ExpectedCalls = nil
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingCrawlerFeeds).Return("bad=" + feedHost + "/missing").Maybe()
	_, err = svc.Refresh(context.Background())

	// then a crawler is not suddenly blocked because a feed had an outage
	require.Error(t, err)
	assert.Len(t, ranges(t, svc), 2)
}

func TestRefresh_EmptySettingClearsTheRanges(t *testing.T) {
	// given a feed that was loaded once
	svc, settingsSvc := newService(t, "good="+feedHost+"/bing")
	_, err := svc.Refresh(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, ranges(t, svc))

	// when the operator removes every feed
	settingsSvc.ExpectedCalls = nil
	settingsSvc.EXPECT().Get(mock.Anything, config.SettingCrawlerFeeds).Return("").Maybe()
	count, err := svc.Refresh(context.Background())

	// then nothing is allowlisted any more
	require.NoError(t, err)
	assert.Equal(t, 0, count)
	assert.Empty(t, ranges(t, svc))
}

func TestRanges_IsEmptyBeforeTheFirstRefresh(t *testing.T) {
	// given a service the job has not run yet
	svc, _ := newService(t, "")

	// when
	got, err := svc.Ranges(context.Background())

	// then the request path must not blow up
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestRanges_ReportsAFailedRead(t *testing.T) {
	// given a cache that fails rather than misses
	store := engine.NewMockEngine(t)
	store.EXPECT().Enabled().Return(true).Maybe()
	store.EXPECT().Get(mock.Anything, cache.CrawlerRanges.Key().String()).Return(nil, errors.New("connection refused")).Once()

	svc := New(settings.NewMockService(t), cache.NewManager(store))

	// when
	got, err := svc.Ranges(context.Background())

	// then the failure is returned, not passed off as no ranges
	require.ErrorContains(t, err, "connection refused")
	assert.Nil(t, got)
}

func TestFetch_RefusesAFeedOnANonPublicAddress(t *testing.T) {
	// given
	svc := New(nil, nil)

	// when
	_, err := svc.fetch(t.Context(), "https://127.0.0.1:1/ranges.json")

	// then
	require.ErrorIs(t, err, httpclient.ErrBlockedAddress)
}

func TestValidator(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "a real feed passes", value: "microsoft=" + feedHost + "/bing"},
		{name: "an empty setting is allowed", value: ""},
		{name: "a malformed entry is rejected", value: "just-some-text", wantErr: true},
		{name: "plain http is rejected", value: "x=http://example.com/a.json", wantErr: true},
		{name: "a url that is not json is rejected", value: "x=" + feedHost + "/html", wantErr: true},
		{name: "json with no usable prefixes is rejected", value: "x=" + feedHost + "/empty", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			svc, _ := newService(t, "")

			// when
			err := Validator(svc)(context.Background(), tc.value)

			// then a bad url is caught on save rather than failing quietly in a job at 3am
			if tc.wantErr {
				require.Error(t, err)

				return
			}
			require.NoError(t, err)
		})
	}
}

func ranges(t *testing.T, svc *Service) []netip.Prefix {
	t.Helper()

	got, err := svc.Ranges(context.Background())
	require.NoError(t, err)

	return got
}

func containsAddr(ranges []netip.Prefix, raw string) bool {
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return false
	}

	for _, prefix := range ranges {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}
