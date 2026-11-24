package og

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"testing"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"
	"fanfiction.moe/internal/storage/engine"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type (
	imageMocks struct {
		fanfics    *repository.MockFanficRepository
		characters *repository.MockCharacterRepository
		series     *repository.MockSeriesRepository
		categories *repository.MockCategoryRepository
		storage    *storage.MockService
	}
)

func newTestImageService(t *testing.T) (*ImageService, *imageMocks) {
	t.Helper()

	m := &imageMocks{
		fanfics:    repository.NewMockFanficRepository(t),
		characters: repository.NewMockCharacterRepository(t),
		series:     repository.NewMockSeriesRepository(t),
		categories: repository.NewMockCategoryRepository(t),
		storage:    storage.NewMockService(t),
	}
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe").Maybe()

	svc, err := NewImageService(m.fanfics, m.characters, m.series, m.categories, m.storage, siteSettings, cache.NewManager(engines.NewInMemory(8<<20)))
	require.NoError(t, err)

	return svc, m
}

func pngCover(t *testing.T) []byte {
	t.Helper()

	cover := image.NewRGBA(image.Rect(0, 0, 200, 300))
	cover.Set(1, 1, color.RGBA{G: 200, A: 255})

	var out bytes.Buffer
	require.NoError(t, png.Encode(&out, cover))

	return out.Bytes()
}

func TestStoryCard_OnlyForStoriesSharedWithEveryone(t *testing.T) {
	tests := []struct {
		name string
		row  *model.Fanfic
	}{
		{name: "missing", row: nil},
		{name: "members only", row: story(func(f *model.FanficSummary) { f.Visibility = "registered" })},
		{name: "a draft", row: story(func(f *model.FanficSummary) { f.Status = "draft" })},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestImageService(t)
			id := uuid.New()
			m.fanfics.EXPECT().GetByID(mock.Anything, id).Return(tt.row, nil)

			// when
			_, err := svc.StoryCard(context.Background(), id)

			// then
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func TestStoryCard_DrawsTheCoverOnceAndServesTheCardFromTheCache(t *testing.T) {
	// given a public story with a stored cover, whose cover may only be read once
	svc, m := newTestImageService(t)
	row := story(nil)
	row.Relations.Categories = []model.FanficCategory{{ID: uuid.New(), Name: "GOSICK", Kind: "media"}}
	info := engine.ObjectInfo{Key: "fanfics/lamps.webp"}
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil).Twice()
	m.storage.EXPECT().Stat(mock.Anything, "fanfics/lamps.webp").Return(info, nil).Once()
	m.storage.EXPECT().Open(mock.Anything, info).Return(io.NopCloser(bytes.NewReader(pngCover(t))), nil).Once()

	// when
	first, firstErr := svc.StoryCard(context.Background(), row.ID)
	second, secondErr := svc.StoryCard(context.Background(), row.ID)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, first, second)
	config, err := jpeg.DecodeConfig(bytes.NewReader(first))
	require.NoError(t, err)
	assert.Equal(t, CardWidth, config.Width)
}

func TestStoryCard_LeavesTheCoverOfAnExplicitStoryUnread(t *testing.T) {
	// given
	svc, m := newTestImageService(t)
	row := story(func(f *model.FanficSummary) { f.Rating = "explicit" })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)

	// when
	data, err := svc.StoryCard(context.Background(), row.ID)

	// then the storage mock fails the test if the cover is read
	require.NoError(t, err)
	assert.NotEmpty(t, data)
}

func TestCharacterPicture_ServesAnUploadedPictureAsJPEGFromTheCache(t *testing.T) {
	// given a character whose stored picture may only be read once
	svc, m := newTestImageService(t)
	id := uuid.New()
	row := &model.Character{CharacterSummary: model.CharacterSummary{ID: id, Name: "Lila", Image: model.Image{URL: "/uploads/characters/lila.webp"}}}
	info := engine.ObjectInfo{Key: "characters/lila.webp"}
	m.characters.EXPECT().GetByID(mock.Anything, id).Return(row, nil).Twice()
	m.storage.EXPECT().Stat(mock.Anything, "characters/lila.webp").Return(info, nil).Once()
	m.storage.EXPECT().Open(mock.Anything, info).Return(io.NopCloser(bytes.NewReader(pngCover(t))), nil).Once()

	// when
	first, firstErr := svc.CharacterPicture(context.Background(), id)
	second, secondErr := svc.CharacterPicture(context.Background(), id)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, first, second)
	config, err := jpeg.DecodeConfig(bytes.NewReader(first))
	require.NoError(t, err)
	assert.Equal(t, 200, config.Width)
	assert.Equal(t, 300, config.Height)
}

func TestCharacterPicture_HasNothingForACharacterWithoutAStoredPicture(t *testing.T) {
	tests := []struct {
		name string
		row  *model.Character
	}{
		{name: "missing", row: nil},
		{name: "no picture", row: &model.Character{}},
		{name: "a picture hosted by the source", row: &model.Character{CharacterSummary: model.CharacterSummary{Image: model.Image{URL: "https://s4.anilist.co/file/featherine.jpg"}}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			svc, m := newTestImageService(t)
			id := uuid.New()
			m.characters.EXPECT().GetByID(mock.Anything, id).Return(tt.row, nil)

			// when
			_, err := svc.CharacterPicture(context.Background(), id)

			// then
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func TestStoryCard_ReportsACoverThatCannotBeRead(t *testing.T) {
	// given
	svc, m := newTestImageService(t)
	row := story(nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.storage.EXPECT().Stat(mock.Anything, "fanfics/lamps.webp").Return(engine.ObjectInfo{}, errors.New("bucket unreachable"))

	// when
	_, err := svc.StoryCard(context.Background(), row.ID)

	// then
	require.EqualError(t, err, "bucket unreachable")
}

func TestSeriesCover_ServesAnUploadedCoverAsJPEG(t *testing.T) {
	// given a series with a stored cover
	svc, m := newTestImageService(t)
	id := uuid.New()
	info := engine.ObjectInfo{Key: "series/lamps.webp"}
	m.series.EXPECT().Get(mock.Anything, id).Return(&model.Series{ID: id, Cover: model.Image{URL: "/uploads/series/lamps.webp"}}, nil)
	m.storage.EXPECT().Stat(mock.Anything, "series/lamps.webp").Return(info, nil)
	m.storage.EXPECT().Open(mock.Anything, info).Return(io.NopCloser(bytes.NewReader(pngCover(t))), nil)

	// when
	got, err := svc.SeriesCover(context.Background(), id)

	// then
	require.NoError(t, err)
	_, err = jpeg.DecodeConfig(bytes.NewReader(got))
	require.NoError(t, err)
}

func TestSeriesCover_HasNothingForAMissingSeriesOrOneWithoutACover(t *testing.T) {
	// given
	svc, m := newTestImageService(t)
	missing, bare := uuid.New(), uuid.New()
	m.series.EXPECT().Get(mock.Anything, missing).Return(nil, daoerr.ErrNotFound)
	m.series.EXPECT().Get(mock.Anything, bare).Return(&model.Series{ID: bare}, nil)

	// when
	_, missingErr := svc.SeriesCover(context.Background(), missing)
	_, bareErr := svc.SeriesCover(context.Background(), bare)

	// then
	assert.ErrorIs(t, missingErr, ErrNotFound)
	assert.ErrorIs(t, bareErr, ErrNotFound)
}

func TestUniverseCover_ServesAnUploadedCoverAndNothingForOtherCategories(t *testing.T) {
	// given a universe with a stored cover, and a fandom
	svc, m := newTestImageService(t)
	universe, fandom := uuid.New(), uuid.New()
	info := engine.ObjectInfo{Key: "universes/isles.webp"}
	m.categories.EXPECT().GetByID(mock.Anything, universe).Return(&model.Category{ID: universe, Universe: &model.CategoryUniverse{Cover: model.Image{URL: "/uploads/universes/isles.webp"}}}, nil)
	m.categories.EXPECT().GetByID(mock.Anything, fandom).Return(&model.Category{ID: fandom}, nil)
	m.storage.EXPECT().Stat(mock.Anything, "universes/isles.webp").Return(info, nil)
	m.storage.EXPECT().Open(mock.Anything, info).Return(io.NopCloser(bytes.NewReader(pngCover(t))), nil)

	// when
	got, err := svc.UniverseCover(context.Background(), universe)
	_, fandomErr := svc.UniverseCover(context.Background(), fandom)

	// then
	require.NoError(t, err)
	assert.NotEmpty(t, got)
	assert.ErrorIs(t, fandomErr, ErrNotFound)
}
