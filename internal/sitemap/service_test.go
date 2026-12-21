package sitemap

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T) (Service, *repository.MockFanficRepository, *repository.MockCategoryRepository) {
	t.Helper()

	fanfics := repository.NewMockFanficRepository(t)
	categories := repository.NewMockCategoryRepository(t)
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.moe/").Maybe()

	return NewService(fanfics, categories, siteSettings, cache.NewManager(engines.NewInMemory(1<<20))), fanfics, categories
}

func TestRobots_LetsSearchInAndKeepsAIOut(t *testing.T) {
	// given
	svc, _, _ := newTestService(t)

	// when
	got := string(svc.Robots(context.Background()))

	// then
	assert.True(t, strings.HasPrefix(got, "User-agent: *\nContent-Signal: search=yes, ai-input=no, ai-train=no\nAllow: /\n"))
	assert.Contains(t, got, "Disallow: /api/\n")
	assert.Contains(t, got, "User-agent: GPTBot\n")
	assert.Contains(t, got, "User-agent: ClaudeBot\n")
	assert.Contains(t, got, "User-agent: Google-Extended\n")
	assert.Contains(t, got, "User-agent: Anchor Browser\nDisallow: /\n")
	assert.True(t, strings.HasSuffix(got, "Sitemap: https://fanfiction.moe/sitemap.xml\n"))
}

func TestIndex_ListsOneFilePerFiftyThousandURLs(t *testing.T) {
	// given 3 fandoms and universes and 50,001 stories, so two story files start
	svc, fanfics, categories := newTestService(t)
	categories.EXPECT().CountSitemap(mock.Anything).Return(3, nil).Once()
	fanfics.EXPECT().ListSitemapStarts(mock.Anything, urlsPerFile).Return([]model.SitemapStart{{ID: uuid.New()}, {ID: uuid.New()}}, nil).Once()

	// when
	body, err := svc.Index(context.Background())

	// then
	require.NoError(t, err)
	got := string(body)
	assert.Contains(t, got, `<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	assert.Equal(t, 4, strings.Count(got, "<sitemap>"))
	assert.Contains(t, got, "<loc>https://fanfiction.moe/sitemap/pages.xml</loc>")
	assert.Contains(t, got, "<loc>https://fanfiction.moe/sitemap/categories/0.xml</loc>")
	assert.Contains(t, got, "<loc>https://fanfiction.moe/sitemap/stories/0.xml</loc>")
	assert.Contains(t, got, "<loc>https://fanfiction.moe/sitemap/stories/1.xml</loc>")
	assert.NotContains(t, got, "categories/1.xml")
}

func TestIndex_IsCachedBetweenRequests(t *testing.T) {
	// given counts that may only be read once
	svc, fanfics, categories := newTestService(t)
	categories.EXPECT().CountSitemap(mock.Anything).Return(0, nil).Once()
	fanfics.EXPECT().ListSitemapStarts(mock.Anything, urlsPerFile).Return([]model.SitemapStart{}, nil).Once()

	// when
	first, firstErr := svc.Index(context.Background())
	second, secondErr := svc.Index(context.Background())

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, first, second)
	assert.Equal(t, 1, strings.Count(string(first), "<sitemap>"))
}

func TestIndex_ReturnsCountErrors(t *testing.T) {
	// given
	svc, _, categories := newTestService(t)
	categories.EXPECT().CountSitemap(mock.Anything).Return(0, errors.New("db down"))

	// when
	_, err := svc.Index(context.Background())

	// then
	require.EqualError(t, err, "db down")
}

func TestPages_ListsTheStaticPages(t *testing.T) {
	// given
	svc, _, _ := newTestService(t)

	// when
	body, err := svc.Pages(context.Background())

	// then
	require.NoError(t, err)
	assert.Contains(t, string(body), "<loc>https://fanfiction.moe/privacy</loc>")
}

func TestCategories_ListsFandomsAndUniversesOfTheFile(t *testing.T) {
	// given
	svc, _, categories := newTestService(t)
	fandom := uuid.New()
	universe := uuid.New()
	categories.EXPECT().ListSitemap(mock.Anything, urlsPerFile, 0).Return([]model.SitemapCategory{{ID: fandom, Kind: "media"}, {ID: universe, Kind: "universe"}}, nil)

	// when
	body, err := svc.Categories(context.Background(), 0)

	// then
	require.NoError(t, err)
	got := string(body)
	assert.Contains(t, got, "<loc>https://fanfiction.moe/categories/"+fandom.String()+"</loc>")
	assert.Contains(t, got, "<loc>https://fanfiction.moe/universes/"+universe.String()+"</loc>")
}

func TestStories_ReadsTheFilesSliceAndCachesIt(t *testing.T) {
	// given the second file of stories, which may only be read once, starting where the starts say
	svc, fanfics, _ := newTestService(t)
	storyID := uuid.New()
	secondStart := model.SitemapStart{CreatedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), ID: uuid.New()}
	fanfics.EXPECT().ListSitemapStarts(mock.Anything, urlsPerFile).Return([]model.SitemapStart{{ID: uuid.New()}, secondStart}, nil).Once()
	fanfics.EXPECT().ListSitemap(mock.Anything, secondStart, urlsPerFile).Return([]model.SitemapStory{{ID: storyID, EditedAt: time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC)}}, nil).Once()

	// when
	first, firstErr := svc.Stories(context.Background(), 1)
	second, secondErr := svc.Stories(context.Background(), 1)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Contains(t, string(first), "<loc>https://fanfiction.moe/stories/"+storyID.String()+"</loc>\n    <lastmod>2026-11-03</lastmod>")
	assert.Equal(t, first, second)
}

func TestStories_RefusesFilesThatDoNotExist(t *testing.T) {
	tests := []struct {
		name string
		file int
		read bool
	}{
		{name: "past the last story", file: 3, read: true},
		{name: "a negative number", file: -1},
		{name: "beyond what an offset can hold", file: maxFile + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, fanfics, _ := newTestService(t)
			if tt.read {
				fanfics.EXPECT().ListSitemapStarts(mock.Anything, urlsPerFile).Return([]model.SitemapStart{{ID: uuid.New()}}, nil)
			}

			// when
			_, err := svc.Stories(context.Background(), tt.file)

			// then
			require.ErrorIs(t, err, ErrNoSuchFile)
		})
	}
}

func TestTDMRep_ReservesEveryPath(t *testing.T) {
	// given
	svc, _, _ := newTestService(t)

	// when
	body, err := svc.TDMRep(context.Background())

	// then
	require.NoError(t, err)
	var rules []map[string]any
	require.NoError(t, json.Unmarshal(body, &rules))
	require.Len(t, rules, 1)
	assert.Equal(t, "/*", rules[0]["location"])
	assert.InDelta(t, 1, rules[0]["tdm-reservation"], 0)
	assert.Equal(t, "https://fanfiction.moe/terms", rules[0]["tdm-policy"])
}

func appLinksService(t *testing.T, signingKey string) Service {
	t.Helper()

	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingAppSigningKey).Return(signingKey)

	return NewService(repository.NewMockFanficRepository(t), repository.NewMockCategoryRepository(t), siteSettings, cache.NewManager(engines.NewInMemory(1<<20)))
}

func TestAppLinks_NamesTheAppAndEverySigningKey(t *testing.T) {
	// given
	first := strings.Repeat("AB:", 31) + "AB"
	second := strings.Repeat("0F:", 31) + "0F"
	svc := appLinksService(t, first+", "+strings.Repeat("0f", 32)+"\n"+strings.ToLower(first))

	// when
	body, err := svc.AppLinks(context.Background())

	// then
	require.NoError(t, err)
	assert.JSONEq(t, `[{
		"relation": ["delegate_permission/common.handle_all_urls"],
		"target": {"namespace": "android_app", "package_name": "moe.fanfiction.app", "sha256_cert_fingerprints": ["`+first+`", "`+second+`", "`+first+`"]}
	}]`, string(body))
}

func TestAppLinks_FailsOnAStoredKeyThatIsNotAFingerprint(t *testing.T) {
	// given
	svc := appLinksService(t, "AA:BB")

	// when
	_, err := svc.AppLinks(context.Background())

	// then
	assert.ErrorIs(t, err, ErrBadSigningKey)
}

func TestSigningKeyValidator_RefusesAnythingButSha256Fingerprints(t *testing.T) {
	for _, value := range []string{"AA:BB", strings.Repeat("ZZ", 32), strings.Repeat("AB", 31)} {
		t.Run(value, func(t *testing.T) {
			// when
			err := SigningKeyValidator(context.Background(), value)

			// then
			var rejected *settings.RejectedError
			require.ErrorAs(t, err, &rejected)
			assert.ErrorIs(t, err, ErrBadSigningKey)
		})
	}

	assert.NoError(t, SigningKeyValidator(context.Background(), ""))
	assert.NoError(t, SigningKeyValidator(context.Background(), strings.Repeat("ab", 32)))
}

func TestAppLinks_NamesNoAppUntilASigningKeyIsSaved(t *testing.T) {
	// given
	svc := appLinksService(t, "  ")

	// when
	body, err := svc.AppLinks(context.Background())

	// then
	require.NoError(t, err)
	assert.JSONEq(t, `[]`, string(body))
}
