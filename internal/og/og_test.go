package og

import (
	"context"
	"strings"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const (
	shell = `<head>
        <title>fanfiction.moe</title>
        <meta
            name="description"
            content="Default description"
        />
        <meta name="robots" content="index, follow, noai, noimageai" />
        <link rel="canonical" href="https://fanfiction.moe/" />
        <meta property="og:title" content="fanfiction.moe" />
        <meta property="og:description" content="Default description" />
        <meta property="og:url" content="https://fanfiction.moe/" />
        <meta property="og:type" content="website" />
        <meta name="twitter:card" content="summary" />
        <meta name="twitter:title" content="fanfiction.moe" />
        <meta name="twitter:description" content="Default description" />
    </head>`
)

type (
	testMocks struct {
		fanfics    *repository.MockFanficRepository
		users      *repository.MockUserRepository
		categories *repository.MockCategoryRepository
		characters *repository.MockCharacterRepository
	}
)

func newTestResolver(t *testing.T) (Resolver, *testMocks) {
	t.Helper()

	m := &testMocks{
		fanfics:    repository.NewMockFanficRepository(t),
		users:      repository.NewMockUserRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
	}
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.moe/").Maybe()
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe").Maybe()
	siteSettings.EXPECT().Get(mock.Anything, config.SettingOGDefaultImage).Return("").Maybe()

	return NewResolver(m.fanfics, m.users, m.categories, m.characters, siteSettings), m
}

func TestResolve_APageWithoutItsOwnImageUsesTheBuiltInOne(t *testing.T) {
	// given
	resolver, _ := newTestResolver(t)

	// when
	got := resolver.Resolve(context.Background(), "/")

	// then
	assert.Equal(t, "https://fanfiction.moe/Featherine.jpg", got.Image)
	assert.Equal(t, 2000, got.ImageWidth)
	assert.Equal(t, 1500, got.ImageHeight)
	assert.Equal(t, "fanfiction.moe", got.ImageAlt)
}

func TestResolve_TheDefaultImageSettingReplacesTheBuiltInOne(t *testing.T) {
	// given
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.moe/")
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")
	siteSettings.EXPECT().Get(mock.Anything, config.SettingOGDefaultImage).Return("/uploads/branding/og_default_1.jpg")
	resolver := NewResolver(repository.NewMockFanficRepository(t), repository.NewMockUserRepository(t), repository.NewMockCategoryRepository(t), repository.NewMockCharacterRepository(t), siteSettings)

	// when
	got := resolver.Resolve(context.Background(), "/")

	// then its size is unknown, so none is claimed, and it still gets the large embed
	assert.Equal(t, "https://fanfiction.moe/uploads/branding/og_default_1.jpg", got.Image)
	assert.Zero(t, got.ImageWidth)
	assert.True(t, got.WideImage)
}

func TestResolve_AStoryKeepsItsOwnImageOverTheDefault(t *testing.T) {
	// given
	resolver, m := newTestResolver(t)
	row := story(nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	got := resolver.Resolve(context.Background(), "/stories/"+row.ID.String())

	// then
	assert.Contains(t, got.Image, StoryCardPath)
}

func TestRender_AWideDefaultImageGetsTheLargeEmbed(t *testing.T) {
	// given
	meta := Meta{Image: "https://fanfiction.moe/uploads/branding/og_default_1.jpg", WideImage: true}

	// when
	got := string(Render([]byte(shell), meta))

	// then
	assert.Contains(t, got, `<meta name="twitter:card" content="summary_large_image" />`)
	assert.NotContains(t, got, "og:image:width")
}

func story(edit func(*model.FanficSummary)) *model.Fanfic {
	row := &model.Fanfic{FanficSummary: model.FanficSummary{
		ID:         uuid.New(),
		Title:      "Lamps & Ladders",
		Summary:    "A tower.\n\nA lamp.",
		Rating:     "teen",
		Status:     "complete",
		Visibility: "public",
		Cover:      model.Image{URL: "/uploads/fanfics/lamps.webp"},
		Author:     model.UserSummary{Username: "marginalia", DisplayName: "Marginalia"},
	}}
	if edit != nil {
		edit(&row.FanficSummary)
	}

	return row
}

func TestResolve_APublicStoryNamesItsWriterSummaryAndCard(t *testing.T) {
	// given
	r, m := newTestResolver(t)
	row := story(func(f *model.FanficSummary) { f.UpdatedAt = "2026-11-05T20:00:00Z" })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	got := r.Resolve(context.Background(), "/stories/"+row.ID.String())

	// then
	assert.Equal(t, "Lamps & Ladders by Marginalia | fanfiction.moe", got.Title)
	assert.Equal(t, "A tower. A lamp.", got.Description)
	assert.Equal(t, "https://fanfiction.moe/og-image/stories/"+row.ID.String()+".jpg?v="+version(row.UpdatedAt), got.Image)
	assert.Equal(t, "“Lamps & Ladders” by Marginalia, on fanfiction.moe", got.ImageAlt)
	assert.Equal(t, CardWidth, got.ImageWidth)
	assert.Equal(t, CardHeight, got.ImageHeight)
	assert.Equal(t, "article", got.Type)
	assert.Equal(t, IndexRobots, got.Robots)
	assert.Equal(t, "https://fanfiction.moe/stories/"+row.ID.String(), got.Canonical)
}

func TestResolve_TheCardAddressChangesWhenTheStoryDoes(t *testing.T) {
	// given the same story before and after an edit
	r, m := newTestResolver(t)
	before := story(func(f *model.FanficSummary) { f.UpdatedAt = "2026-11-05T20:00:00Z" })
	after := *before
	after.UpdatedAt = "2026-11-06T09:30:00Z"
	m.fanfics.EXPECT().GetByID(mock.Anything, before.ID).Return(before, nil).Once()
	m.fanfics.EXPECT().GetByID(mock.Anything, before.ID).Return(&after, nil).Once()

	// when
	first := r.Resolve(context.Background(), "/stories/"+before.ID.String())
	second := r.Resolve(context.Background(), "/stories/"+before.ID.String())

	// then platforms that cache by address fetch the new card
	assert.NotEqual(t, first.Image, second.Image)
}

func TestResolve_AMatureStoryShowsNoSummaryButStillACard(t *testing.T) {
	// given
	r, m := newTestResolver(t)
	row := story(func(f *model.FanficSummary) { f.Rating = "explicit" })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	got := r.Resolve(context.Background(), "/stories/"+row.ID.String()+"/chapters/2")

	// then the card itself leaves the cover and summary out
	assert.Equal(t, "A story rated Explicit on fanfiction.moe.", got.Description)
	assert.True(t, strings.HasPrefix(got.Image, "https://fanfiction.moe/og-image/stories/"+row.ID.String()+".jpg"))
}

func TestResolve_HidesStoriesNotSharedWithEveryone(t *testing.T) {
	tests := []struct {
		name string
		edit func(*model.FanficSummary)
	}{
		{name: "members only", edit: func(f *model.FanficSummary) { f.Visibility = "registered" }},
		{name: "a draft", edit: func(f *model.FanficSummary) { f.Status = "draft" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			r, m := newTestResolver(t)
			row := story(tt.edit)
			m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

			// when
			got := r.Resolve(context.Background(), "/stories/"+row.ID.String())

			// then
			assert.Equal(t, HiddenRobots, got.Robots)
			assert.Empty(t, got.Title)
			assert.Empty(t, got.Description)
		})
	}
}

func TestResolve_PrivateAreasAreNotIndexed(t *testing.T) {
	for _, path := range []string{"/account/sign-in", "/messages/abc", "/stories/abc/edit", "/admin", "/search"} {
		t.Run(path, func(t *testing.T) {
			// given
			r, _ := newTestResolver(t)

			// when
			got := r.Resolve(context.Background(), path)

			// then
			assert.Equal(t, HiddenRobots, got.Robots)
		})
	}
}

func TestResolve_AProfileUsesTheNameAndIntroduction(t *testing.T) {
	// given
	r, m := newTestResolver(t)
	m.users.EXPECT().GetByUsername(mock.Anything, "marginalia").Return(&model.User{Username: "marginalia", DisplayName: "Marginalia", Bio: "Lamps."}, nil)

	// when
	got := r.Resolve(context.Background(), "/users/marginalia/bookmarks")

	// then
	assert.Equal(t, "Marginalia (@marginalia) | fanfiction.moe", got.Title)
	assert.Equal(t, "Lamps.", got.Description)
}

func TestResolve_AStaticPageHasItsOwnTitle(t *testing.T) {
	// given
	r, _ := newTestResolver(t)

	// when
	got := r.Resolve(context.Background(), "/privacy")

	// then
	assert.Equal(t, "Privacy notice | fanfiction.moe", got.Title)
	assert.NotEmpty(t, got.Description)
	assert.Equal(t, IndexRobots, got.Robots)
}

func TestRender_RewritesTheShellAndEscapes(t *testing.T) {
	// given
	meta := Meta{
		Title:       `Lamps & "Ladders"`,
		Description: "A <tower>.",
		Image:       "https://fanfiction.moe/uploads/a.webp",
		Canonical:   "https://fanfiction.moe/stories/1",
		Robots:      HiddenRobots,
	}

	// when
	got := string(Render([]byte(shell), meta))

	// then
	assert.Contains(t, got, "<title>Lamps &amp; &#34;Ladders&#34;</title>")
	assert.Contains(t, got, `content="A &lt;tower&gt;."`)
	assert.NotContains(t, got, "Default description")
	assert.Contains(t, got, `<meta name="robots" content="noindex, nofollow, noai, noimageai" />`)
	assert.Contains(t, got, `<link rel="canonical" href="https://fanfiction.moe/stories/1" />`)
	assert.Contains(t, got, `<meta property="og:image" content="https://fanfiction.moe/uploads/a.webp" />`)
	assert.Equal(t, 1, strings.Count(got, "</head>"))
}

func TestRender_AWideCardAsksForTheLargeEmbed(t *testing.T) {
	// given
	meta := Meta{
		Title:       "Lamps",
		Type:        "article",
		Image:       "https://fanfiction.moe/og-image/stories/1.jpg?v=a&b",
		ImageAlt:    "“Lamps” by Marginalia",
		ImageWidth:  CardWidth,
		ImageHeight: CardHeight,
	}

	// when
	got := string(Render([]byte(shell), meta))

	// then
	assert.Contains(t, got, `<meta property="og:type" content="article" />`)
	assert.Contains(t, got, `<meta name="twitter:card" content="summary_large_image" />`)
	assert.Contains(t, got, `<meta property="og:image" content="https://fanfiction.moe/og-image/stories/1.jpg?v=a&amp;b" />`)
	assert.Contains(t, got, `<meta property="og:image:width" content="1200" />`)
	assert.Contains(t, got, `<meta property="og:image:height" content="630" />`)
	assert.Contains(t, got, `<meta property="og:image:alt" content="“Lamps” by Marginalia" />`)
	assert.Contains(t, got, `<meta name="twitter:image:alt" content="“Lamps” by Marginalia" />`)
}

func TestRender_ASquareImageKeepsTheSmallEmbed(t *testing.T) {
	// given a profile avatar, whose size is not known
	meta := Meta{Title: "Marginalia", Image: "https://fanfiction.moe/uploads/avatar.webp"}

	// when
	got := string(Render([]byte(shell), meta))

	// then
	assert.Contains(t, got, `<meta name="twitter:card" content="summary" />`)
	assert.NotContains(t, got, "og:image:width")
}

func TestRender_LeavesTheShellAloneWithoutMeta(t *testing.T) {
	// when
	got := string(Render([]byte(shell), Meta{}))

	// then
	assert.Equal(t, shell, got)
}
