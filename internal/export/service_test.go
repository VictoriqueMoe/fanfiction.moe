package export

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/export/engine"
	"fanfiction.moe/internal/fanfic"
	importengine "fanfiction.moe/internal/importer/engine"
	importengines "fanfiction.moe/internal/importer/engines"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"
	storageengine "fanfiction.moe/internal/storage/engine"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestStory_RefusesAnUnknownFormat(t *testing.T) {
	// given
	fanfics := fanfic.NewMockService(t)
	storyID := uuid.New()
	fanfics.EXPECT().StoryForDownload(mock.Anything, storyID, uuid.Nil).Return(&dto.StoryDownload{Title: "Lamps"}, nil)
	svc := NewService(NewEngineManager(), fanfics, storage.NewMockService(t), settings.NewMockService(t))

	// when
	_, err := svc.Story(context.Background(), uuid.Nil, storyID, engine.Format("pdf"))

	// then
	assert.ErrorIs(t, err, ErrUnknownFormat)
}

func TestStory_PassesOnAStoryThatCannotBeDownloaded(t *testing.T) {
	// given
	fanfics := fanfic.NewMockService(t)
	storyID := uuid.New()
	fanfics.EXPECT().StoryForDownload(mock.Anything, storyID, uuid.Nil).Return(nil, fanfic.ErrNotFound)
	svc := NewService(NewEngineManager(), fanfics, storage.NewMockService(t), settings.NewMockService(t))

	// when
	_, err := svc.Story(context.Background(), uuid.Nil, storyID, engine.FormatEPUB)

	// then
	assert.ErrorIs(t, err, fanfic.ErrNotFound)
}

func TestStory_ChargesOneReadPerChapter(t *testing.T) {
	// given
	fanfics := fanfic.NewMockService(t)
	storyID := uuid.New()
	fanfics.EXPECT().StoryForDownload(mock.Anything, storyID, uuid.Nil).Return(&dto.StoryDownload{
		Title:    "Two Parts",
		SiteName: "fanfiction.moe",
		Chapters: []dto.DownloadChapter{{Body: "<p>a</p>"}, {Body: "<p>b</p>"}},
	}, nil)
	svc := NewService(NewEngineManager(), fanfics, storage.NewMockService(t), settings.NewMockService(t))

	// when
	got, err := svc.Story(context.Background(), uuid.Nil, storyID, engine.FormatHTML)

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, got.Reads)
	assert.Equal(t, "text/html; charset=utf-8", got.ContentType)
	assert.True(t, strings.HasPrefix(got.FileName, "fanfiction.moe - Two Parts - "))
	assert.True(t, strings.HasSuffix(got.FileName, ".html"))
}

func TestBackup_RestoresThroughTheImporterWithItsCover(t *testing.T) {
	// given a writer with one story and a stored cover
	fanfics := fanfic.NewMockService(t)
	stored := storage.NewMockService(t)
	siteSettings := settings.NewMockService(t)
	userID := uuid.New()
	cover := storageengine.ObjectInfo{Key: "fanfics/lamps.webp"}
	fanfics.EXPECT().BackupStories(mock.Anything, userID).Return([]dto.BackupStory{{
		Title:      "Lamps",
		Status:     "complete",
		Categories: []dto.BackupCategory{{Name: "GOSICK", Kind: "media", MediaType: "anime"}},
		Chapters:   []dto.BackupChapter{{Title: "One", Body: "<p>Lit.</p>"}},
		Cover:      "covers/lamps.webp",
		CoverKey:   "fanfics/lamps.webp",
	}}, nil)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")
	stored.EXPECT().Stat(mock.Anything, "fanfics/lamps.webp").Return(cover, nil)
	stored.EXPECT().Open(mock.Anything, cover, (*storageengine.ByteRange)(nil)).Return(io.NopCloser(strings.NewReader("RIFFwebp")), nil)
	svc := NewService(NewEngineManager(), fanfics, stored, siteSettings)

	// when
	download, err := svc.Backup(context.Background(), userID)
	require.NoError(t, err)
	var out bytes.Buffer
	require.NoError(t, download.Write(&out))
	works, readErr := importengines.NewBackup().Read(context.Background(), importengine.Source{Filename: "backup.zip", Data: out.Bytes()})

	// then
	require.NoError(t, readErr)
	assert.Equal(t, "application/zip", download.ContentType)
	assert.Contains(t, download.FileName, time.Now().UTC().Format("2006-01-02"))
	require.Len(t, works, 1)
	assert.Equal(t, "Lamps", works[0].Title)
	assert.Equal(t, []importengine.Fandom{{Name: "GOSICK", MediaType: "anime"}}, works[0].Fandoms)
	require.NotNil(t, works[0].Cover)
	assert.Equal(t, "RIFFwebp", string(works[0].Cover.Data))
}
