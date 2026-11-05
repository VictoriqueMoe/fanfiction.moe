package sitemap

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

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

	return NewService(fanfics, categories, siteSettings), fanfics, categories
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

func TestSitemap_ListsPagesFandomsUniversesAndPublicStories(t *testing.T) {
	// given
	svc, fanfics, categories := newTestService(t)
	fandom := uuid.New()
	universe := uuid.New()
	storyID := uuid.New()
	categories.EXPECT().ListSitemap(mock.Anything, categoryLimit).Return([]model.SitemapCategory{{ID: fandom, Kind: "media"}, {ID: universe, Kind: "universe"}}, nil)
	fanfics.EXPECT().ListSitemap(mock.Anything, storyLimit).Return([]model.SitemapStory{{ID: storyID, UpdatedAt: time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC)}}, nil)

	// when
	body, err := svc.Sitemap(context.Background())

	// then
	require.NoError(t, err)
	got := string(body)
	assert.Contains(t, got, "<loc>https://fanfiction.moe/privacy</loc>")
	assert.Contains(t, got, "<loc>https://fanfiction.moe/categories/"+fandom.String()+"</loc>")
	assert.Contains(t, got, "<loc>https://fanfiction.moe/universes/"+universe.String()+"</loc>")
	assert.Contains(t, got, "<loc>https://fanfiction.moe/stories/"+storyID.String()+"</loc>\n    <lastmod>2026-11-03</lastmod>")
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
