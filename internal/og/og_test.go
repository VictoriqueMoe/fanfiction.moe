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
        <meta name="twitter:title" content="fanfiction.moe" />
        <meta name="twitter:description" content="Default description" />
    </head>`
)

type (
	testMocks struct {
		fanfics    *repository.MockFanficRepository
		users      *repository.MockUserRepository
		categories *repository.MockCategoryRepository
	}
)

func newTestResolver(t *testing.T) (Resolver, *testMocks) {
	t.Helper()

	m := &testMocks{
		fanfics:    repository.NewMockFanficRepository(t),
		users:      repository.NewMockUserRepository(t),
		categories: repository.NewMockCategoryRepository(t),
	}
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.moe/").Maybe()
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe").Maybe()

	return NewResolver(m.fanfics, m.users, m.categories, siteSettings), m
}

func story(edit func(*model.FanficRow)) *model.FanficRow {
	row := &model.FanficRow{
		ID:                uuid.New(),
		Title:             "Lamps & Ladders",
		Summary:           "A tower.\n\nA lamp.",
		Rating:            "teen",
		Status:            "complete",
		Visibility:        "public",
		CoverImageURL:     "/uploads/fanfics/lamps.webp",
		AuthorUsername:    "marginalia",
		AuthorDisplayName: "Marginalia",
	}
	if edit != nil {
		edit(row)
	}

	return row
}

func TestResolve_APublicStoryNamesItsWriterSummaryAndCover(t *testing.T) {
	// given
	r, m := newTestResolver(t)
	row := story(nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	got := r.Resolve(context.Background(), "/stories/"+row.ID.String())

	// then
	assert.Equal(t, "Lamps & Ladders by Marginalia | fanfiction.moe", got.Title)
	assert.Equal(t, "A tower. A lamp.", got.Description)
	assert.Equal(t, "https://fanfiction.moe/uploads/fanfics/lamps.webp", got.Image)
	assert.Equal(t, IndexRobots, got.Robots)
	assert.Equal(t, "https://fanfiction.moe/stories/"+row.ID.String(), got.Canonical)
}

func TestResolve_AMatureStoryShowsNoSummaryOrCover(t *testing.T) {
	// given
	r, m := newTestResolver(t)
	row := story(func(f *model.FanficRow) { f.Rating = "explicit" })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	got := r.Resolve(context.Background(), "/stories/"+row.ID.String()+"/chapters/2")

	// then
	assert.Equal(t, "A story rated Explicit on fanfiction.moe.", got.Description)
	assert.Empty(t, got.Image)
}

func TestResolve_HidesStoriesNotSharedWithEveryone(t *testing.T) {
	tests := []struct {
		name string
		edit func(*model.FanficRow)
	}{
		{name: "members only", edit: func(f *model.FanficRow) { f.Visibility = "registered" }},
		{name: "a draft", edit: func(f *model.FanficRow) { f.Status = "draft" }},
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

func TestRender_LeavesTheShellAloneWithoutMeta(t *testing.T) {
	// when
	got := string(Render([]byte(shell), Meta{}))

	// then
	assert.Equal(t, shell, got)
}
