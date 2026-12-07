package og

import (
	"context"
	"strings"
	"testing"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/series"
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
		news       *repository.MockAnnouncementRepository
		series     *series.MockService
	}
)

func newTestResolver(t *testing.T) (Resolver, *testMocks) {
	t.Helper()

	m := &testMocks{
		fanfics:    repository.NewMockFanficRepository(t),
		users:      repository.NewMockUserRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		news:       repository.NewMockAnnouncementRepository(t),
		series:     series.NewMockService(t),
	}
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.moe/").Maybe()
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe").Maybe()
	siteSettings.EXPECT().Get(mock.Anything, config.SettingOGDefaultImage).Return("").Maybe()

	return NewResolver(m.fanfics, m.users, m.categories, m.characters, m.news, m.series, siteSettings), m
}

func TestResolve_AnAnnouncementSharesItsTitleAndOpeningWords(t *testing.T) {
	// given
	resolver, m := newTestResolver(t)
	id := uuid.New()
	m.news.EXPECT().Get(mock.Anything, id).Return(&model.Announcement{ID: id, Title: "Doors open", Body: "The library opens at *nine*."}, nil)

	// when
	got := resolver.Resolve(context.Background(), "/announcements/"+id.String())

	// then
	assert.Equal(t, "Doors open | fanfiction.moe", got.Title)
	assert.Equal(t, "The library opens at nine .", got.Description)
	assert.Equal(t, IndexRobots, got.Robots)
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

func TestWithheld_AStoryPageGivesNothingAwayButKeepsItsAddress(t *testing.T) {
	resolver, m := newTestResolver(t)
	row := story(nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	got := resolver.Withheld(context.Background(), "/stories/"+row.ID.String()+"/chapters/2")

	assert.Empty(t, got.Title)
	assert.Empty(t, got.Description)
	assert.Empty(t, got.Type)
	assert.Equal(t, "https://fanfiction.moe/stories/"+row.ID.String()+"/chapters/2", got.Canonical)
	assert.Equal(t, IndexRobots, got.Robots)
	assert.Equal(t, "https://fanfiction.moe/Featherine.jpg", got.Image)
}

func TestWithheld_AStoryOnlyPeopleWithTheLinkCanReadStaysUnindexed(t *testing.T) {
	resolver, m := newTestResolver(t)
	row := story(func(f *model.FanficSummary) { f.Visibility = "unlisted" })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	got := resolver.Withheld(context.Background(), "/stories/"+row.ID.String())

	assert.Empty(t, got.Title)
	assert.Equal(t, HiddenRobots, got.Robots)
}

func TestStoryPath_CoversEveryAddressThatResolvesAStory(t *testing.T) {
	id := uuid.NewString()

	for path, want := range map[string]bool{
		"/stories/" + id:                    true,
		"/stories/" + id + "/chapters/new":  true,
		"/stories/" + id + "/anything/else": true,
		"/stories//" + id:                   true,
		"/x/../stories/" + id:               true,
		"/stories/new":                      true,
		"/stories":                          false,
		"/stories/":                         false,
		"/users/marginalia":                 false,
		"/":                                 false,
	} {
		t.Run(path, func(t *testing.T) {
			assert.Equal(t, want, StoryPath(path))
		})
	}
}

func TestResolve_TheDefaultImageSettingReplacesTheBuiltInOne(t *testing.T) {
	// given
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.moe/")
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")
	siteSettings.EXPECT().Get(mock.Anything, config.SettingOGDefaultImage).Return("/uploads/branding/og_default_1.jpg")
	resolver := NewResolver(repository.NewMockFanficRepository(t), repository.NewMockUserRepository(t), repository.NewMockCategoryRepository(t), repository.NewMockCharacterRepository(t), repository.NewMockAnnouncementRepository(t), series.NewMockService(t), siteSettings)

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
		Summary:    "<p>A tower.</p><p>A lamp.</p>",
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

func TestResolve_AnUnlistedStoryPreviewsForItsLinkButIsNeverIndexed(t *testing.T) {
	// given
	r, m := newTestResolver(t)
	row := story(func(f *model.FanficSummary) { f.Visibility = "unlisted" })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	got := r.Resolve(context.Background(), "/stories/"+row.ID.String())

	// then
	assert.Equal(t, HiddenRobots, got.Robots)
	assert.Equal(t, "Lamps & Ladders by Marginalia | fanfiction.moe", got.Title)
}

func TestResolve_AnAnonymousStoryNamesNoWriter(t *testing.T) {
	// given
	r, m := newTestResolver(t)
	row := story(func(f *model.FanficSummary) { f.Anonymous = true })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	got := r.Resolve(context.Background(), "/stories/"+row.ID.String())

	// then
	assert.Equal(t, "Lamps & Ladders by Anonymous | fanfiction.moe", got.Title)
	assert.Equal(t, "“Lamps & Ladders” by Anonymous, on fanfiction.moe", got.ImageAlt)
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
	m.users.EXPECT().GetByUsername(mock.Anything, "marginalia").Return(&model.User{Username: "marginalia", DisplayName: "Marginalia", Bio: "<p>Lamps.</p>"}, nil)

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

func TestResolve_ACharacterSharesItsFandomAboutTextAndPicture(t *testing.T) {
	// given a character from a source, with a picture hosted by that source
	resolver, m := newTestResolver(t)
	id, fandom := uuid.New(), uuid.New()
	m.characters.EXPECT().GetByID(mock.Anything, id).Return(&model.Character{CharacterSummary: model.CharacterSummary{
		ID:          id,
		CategoryID:  &fandom,
		Name:        "Featherine Augustus Aurora",
		Description: "<p>Featherine is the <em>Witch of the Theatre</em>.</p>",
		Image:       model.Image{URL: "https://s4.anilist.co/file/featherine.jpg"},
	}}, nil)
	m.categories.EXPECT().GetByID(mock.Anything, fandom).Return(&model.Category{ID: fandom, Name: "Umineko: When They Cry"}, nil)

	// when
	got := resolver.Resolve(context.Background(), "/characters/"+id.String())

	// then
	assert.Equal(t, "Featherine Augustus Aurora (Umineko: When They Cry) | fanfiction.moe", got.Title)
	assert.Equal(t, "Featherine is the Witch of the Theatre .", got.Description)
	assert.Equal(t, "https://s4.anilist.co/file/featherine.jpg", got.Image)
	assert.Equal(t, "Featherine Augustus Aurora", got.ImageAlt)
}

func TestResolve_AnOriginalCharacterNamesItsWriterAndSharesItsPictureAsJPEG(t *testing.T) {
	// given an OC in a universe, with an uploaded picture
	resolver, m := newTestResolver(t)
	id, universe := uuid.New(), uuid.New()
	m.characters.EXPECT().GetByID(mock.Anything, id).Return(&model.Character{
		CharacterSummary: model.CharacterSummary{
			ID:         id,
			CategoryID: &universe,
			Name:       "Lila",
			IsOriginal: true,
			Owner:      &model.UserSummary{Username: "victorica"},
			Image:      model.Image{URL: "/uploads/characters/lila.webp"},
		},
		Backstory: "<p>Keeper of the <strong>lamps</strong>.</p>",
	}, nil)
	m.categories.EXPECT().GetByID(mock.Anything, universe).Return(&model.Category{ID: universe, Name: "Lantern Isles"}, nil)

	// when
	got := resolver.Resolve(context.Background(), "/characters/"+id.String())

	// then
	assert.Equal(t, "Lila (Lantern Isles) | fanfiction.moe", got.Title)
	assert.Equal(t, "Original character by victorica. Keeper of the lamps .", got.Description)
	assert.True(t, strings.HasPrefix(got.Image, "https://fanfiction.moe/og-image/characters/"+id.String()+".jpg?v="), got.Image)
}

func TestResolve_ACharacterWithNothingToSayStillNamesItsFandom(t *testing.T) {
	// given
	resolver, m := newTestResolver(t)
	id, fandom := uuid.New(), uuid.New()
	m.characters.EXPECT().GetByID(mock.Anything, id).Return(&model.Character{CharacterSummary: model.CharacterSummary{ID: id, CategoryID: &fandom, Name: "Emil Sinclair"}}, nil)
	m.categories.EXPECT().GetByID(mock.Anything, fandom).Return(&model.Category{ID: fandom, Name: "Limbus Company"}, nil)

	// when
	got := resolver.Resolve(context.Background(), "/characters/"+id.String())

	// then the site's own picture is kept
	assert.Equal(t, "A character from Limbus Company.", got.Description)
	assert.Equal(t, "https://fanfiction.moe/Featherine.jpg", got.Image)
}

func TestRender_LeavesTheShellAloneWithoutMeta(t *testing.T) {
	// when
	got := string(Render([]byte(shell), Meta{}))

	// then
	assert.Equal(t, shell, got)
}

func TestResolve_ASeriesSharesItsTitleSummaryAndCoverAsJPEG(t *testing.T) {
	// given a series readers can open, with an uploaded cover
	resolver, m := newTestResolver(t)
	id := uuid.New()
	m.series.EXPECT().Get(mock.Anything, id, spec.Reader{}).Return(&dto.SeriesResponse{
		ID:            id,
		Author:        dto.UserResponse{Username: "marginalia", DisplayName: "Marginalia"},
		Title:         "The Lamp Years",
		Summary:       "<p>Three winters in the tower.</p>",
		CoverImageURL: "/uploads/series/lamps.webp",
	}, nil)

	// when
	got := resolver.Resolve(context.Background(), "/series/"+id.String())

	// then
	assert.Equal(t, "The Lamp Years by Marginalia | fanfiction.moe", got.Title)
	assert.Equal(t, "Three winters in the tower.", got.Description)
	assert.True(t, strings.HasPrefix(got.Image, "https://fanfiction.moe/og-image/series/"+id.String()+".jpg?v="), got.Image)
	assert.Equal(t, "The Lamp Years", got.ImageAlt)
	assert.Equal(t, IndexRobots, got.Robots)
}

func TestResolve_HidesASeriesReadersCannotOpen(t *testing.T) {
	// given a series whose stories nobody signed out can see
	resolver, m := newTestResolver(t)
	id := uuid.New()
	m.series.EXPECT().Get(mock.Anything, id, spec.Reader{}).Return(nil, series.ErrNotFound)

	// when
	got := resolver.Resolve(context.Background(), "/series/"+id.String())

	// then
	assert.Equal(t, HiddenRobots, got.Robots)
	assert.Empty(t, got.Title)
}

func TestResolve_AUniverseSharesItsCoverAsJPEG(t *testing.T) {
	// given a universe with an uploaded cover
	resolver, m := newTestResolver(t)
	id := uuid.New()
	m.categories.EXPECT().GetByID(mock.Anything, id).Return(&model.Category{
		ID:   id,
		Name: "Lantern Isles",
		Kind: model.CategoryKindUniverse,
		Universe: &model.CategoryUniverse{
			Tagline: "Islands lit by lamps",
			Cover:   model.Image{URL: "/uploads/universes/isles.webp"},
		},
	}, nil)

	// when
	got := resolver.Resolve(context.Background(), "/universes/"+id.String())

	// then
	assert.Equal(t, "Lantern Isles | fanfiction.moe", got.Title)
	assert.Equal(t, "Islands lit by lamps", got.Description)
	assert.True(t, strings.HasPrefix(got.Image, "https://fanfiction.moe/og-image/universes/"+id.String()+".jpg?v="), got.Image)
}
