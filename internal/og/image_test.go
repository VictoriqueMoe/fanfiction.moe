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
		fanfics *repository.MockFanficRepository
		storage *storage.MockService
	}
)

func newTestImageService(t *testing.T) (*ImageService, *imageMocks) {
	t.Helper()

	m := &imageMocks{
		fanfics: repository.NewMockFanficRepository(t),
		storage: storage.NewMockService(t),
	}
	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe").Maybe()

	svc, err := NewImageService(m.fanfics, m.storage, siteSettings, cache.NewManager(engines.NewInMemory(8<<20)))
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
		row  *model.FanficRow
	}{
		{name: "missing", row: nil},
		{name: "members only", row: story(func(f *model.FanficRow) { f.Visibility = "registered" })},
		{name: "a draft", row: story(func(f *model.FanficRow) { f.Status = "draft" })},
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
	// given a public story with a stored cover, whose relations and cover may only be read once
	svc, m := newTestImageService(t)
	row := story(nil)
	info := engine.ObjectInfo{Key: "fanfics/lamps.webp"}
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil).Twice()
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, []uuid.UUID{row.ID}).Return(model.FanficRelationsBatch{
		Categories: map[uuid.UUID][]model.FanficCategoryRow{row.ID: {{ID: uuid.New(), Name: "GOSICK", Kind: "media"}}},
	}, nil).Once()
	m.storage.EXPECT().Stat(mock.Anything, "fanfics/lamps.webp").Return(info, nil).Once()
	m.storage.EXPECT().Open(mock.Anything, info, (*engine.ByteRange)(nil)).Return(io.NopCloser(bytes.NewReader(pngCover(t))), nil).Once()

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
	row := story(func(f *model.FanficRow) { f.Rating = "explicit" })
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, []uuid.UUID{row.ID}).Return(model.FanficRelationsBatch{}, nil)

	// when
	data, err := svc.StoryCard(context.Background(), row.ID)

	// then the storage mock fails the test if the cover is read
	require.NoError(t, err)
	assert.NotEmpty(t, data)
}

func TestStoryCard_ReportsACoverThatCannotBeRead(t *testing.T) {
	// given
	svc, m := newTestImageService(t)
	row := story(nil)
	m.fanfics.EXPECT().GetByID(mock.Anything, row.ID).Return(row, nil)
	m.fanfics.EXPECT().GetRelationsBatch(mock.Anything, []uuid.UUID{row.ID}).Return(model.FanficRelationsBatch{}, nil)
	m.storage.EXPECT().Stat(mock.Anything, "fanfics/lamps.webp").Return(engine.ObjectInfo{}, errors.New("bucket unreachable"))

	// when
	_, err := svc.StoryCard(context.Background(), row.ID)

	// then
	require.EqualError(t, err, "bucket unreachable")
}
