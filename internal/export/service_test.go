package export

import (
	"archive/zip"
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
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"
	storageengine "fanfiction.moe/internal/storage/engine"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func storyFixture(edit func(*model.FanficWhole)) *model.FanficWhole {
	whole := &model.FanficWhole{Fanfic: model.Fanfic{FanficSummary: model.FanficSummary{ID: uuid.New(), Title: "Lamps"}}}
	if edit != nil {
		edit(whole)
	}

	return whole
}

func knownSite(t *testing.T) *settings.MockService {
	t.Helper()

	siteSettings := settings.NewMockService(t)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingBaseURL).Return("https://fanfiction.moe/")
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")

	return siteSettings
}

func TestStoryDownload_GathersTheWholeStory(t *testing.T) {
	// given
	svc := &service{settingsSvc: knownSite(t)}
	whole := storyFixture(func(w *model.FanficWhole) {
		w.Status = model.FanficStatusComplete
		w.Author.Username = "marginalia"
		w.Relations.Categories = []model.FanficCategory{{Name: "GOSICK", Kind: "media"}}
		w.Chapters = []model.FanficChapter{{Title: "One", Body: "<p>a</p>"}, {Title: "Two", Body: "<p>b</p>"}}
	})

	// when
	got := svc.storyDownload(context.Background(), whole)

	// then
	assert.Equal(t, "https://fanfiction.moe/stories/"+whole.ID.String(), got.URL)
	assert.Equal(t, "marginalia", got.Author)
	assert.Equal(t, []string{"GOSICK"}, got.Fandoms)
	assert.Len(t, got.Chapters, 2)
	assert.True(t, got.Complete)
}

func TestStoryDownload_ListsEachStoredPictureOnce(t *testing.T) {
	// given
	svc := &service{settingsSvc: knownSite(t)}
	whole := storyFixture(func(w *model.FanficWhole) {
		w.Chapters = []model.FanficChapter{
			{Body: `<p>a</p><img src="/uploads/story-images/lamp_1.webp" alt="">`},
			{Body: `<img src="/uploads/story-images/lamp_1.webp" alt=""><img src="/uploads/story-images/tower_2.png" alt="">`},
		}
	})

	// when
	got := svc.storyDownload(context.Background(), whole)

	// then
	assert.Equal(t, []dto.DownloadPicture{
		{Source: "/uploads/story-images/lamp_1.webp", Name: "lamp_1.webp", MediaType: "image/webp"},
		{Source: "/uploads/story-images/tower_2.png", Name: "tower_2.png", MediaType: "image/png"},
	}, got.Pictures)
}

func TestBackup_KeepsTheStorysPicturesInAPicturesFolder(t *testing.T) {
	// given
	fanficRepo := repository.NewMockFanficRepository(t)
	stored := storage.NewMockService(t)
	siteSettings := settings.NewMockService(t)
	userID := uuid.New()
	lamp := storageengine.ObjectInfo{Key: "story-images/lamp_1.webp"}
	whole := storyFixture(func(w *model.FanficWhole) {
		w.Chapters = []model.FanficChapter{{Title: "One", Body: `<p>Lit.</p><img src="/uploads/story-images/lamp_1.webp" alt="">`}}
	})
	fanficRepo.EXPECT().ListIDsByAuthor(mock.Anything, userID).Return([]uuid.UUID{whole.ID}, nil)
	fanficRepo.EXPECT().LoadWhole(mock.Anything, whole.ID).Return(whole, nil)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")
	stored.EXPECT().Stat(mock.Anything, "story-images/lamp_1.webp").Return(lamp, nil)
	stored.EXPECT().Open(mock.Anything, lamp).Return(io.NopCloser(strings.NewReader("RIFFlamp")), nil)
	svc := NewService(NewEngineManager(), fanfic.NewMockService(t), fanficRepo, stored, siteSettings)

	// when
	download, err := svc.Backup(context.Background(), userID)
	require.NoError(t, err)
	var out bytes.Buffer
	require.NoError(t, download.Write(&out))

	// then
	archive, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	require.NoError(t, err)
	files := map[string]string{}
	for _, file := range archive.File {
		opened, openErr := file.Open()
		require.NoError(t, openErr)
		body, readErr := io.ReadAll(opened)
		require.NoError(t, readErr)
		require.NoError(t, opened.Close())
		files[file.Name] = string(body)
	}
	assert.Equal(t, "RIFFlamp", files["pictures/lamp_1.webp"])
	assert.Contains(t, files[dto.BackupManifestName], `"source": "/uploads/story-images/lamp_1.webp"`)
	assert.Contains(t, files[dto.BackupManifestName], `"file": "pictures/lamp_1.webp"`)
}

func TestStory_RefusesAnUnknownFormat(t *testing.T) {
	// given
	fanfics := fanfic.NewMockService(t)
	whole := storyFixture(nil)
	storyID := whole.ID
	fanfics.EXPECT().StoryForDownload(mock.Anything, storyID, uuid.Nil).Return(whole, nil)
	svc := NewService(NewEngineManager(), fanfics, repository.NewMockFanficRepository(t), storage.NewMockService(t), knownSite(t))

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
	svc := NewService(NewEngineManager(), fanfics, repository.NewMockFanficRepository(t), storage.NewMockService(t), settings.NewMockService(t))

	// when
	_, err := svc.Story(context.Background(), uuid.Nil, storyID, engine.FormatEPUB)

	// then
	assert.ErrorIs(t, err, fanfic.ErrNotFound)
}

func TestStory_NamesAndTypesTheFileForTheFormat(t *testing.T) {
	// given
	fanfics := fanfic.NewMockService(t)
	whole := storyFixture(func(w *model.FanficWhole) {
		w.Title = "Two Parts"
		w.Chapters = []model.FanficChapter{{Body: "<p>a</p>"}, {Body: "<p>b</p>"}}
	})
	storyID := whole.ID
	fanfics.EXPECT().StoryForDownload(mock.Anything, storyID, uuid.Nil).Return(whole, nil)
	svc := NewService(NewEngineManager(), fanfics, repository.NewMockFanficRepository(t), storage.NewMockService(t), knownSite(t))

	// when
	got, err := svc.Story(context.Background(), uuid.Nil, storyID, engine.FormatHTML)

	// then
	require.NoError(t, err)
	assert.Equal(t, "text/html; charset=utf-8", got.ContentType)
	assert.True(t, strings.HasPrefix(got.FileName, "fanfiction.moe - Two Parts - "))
	assert.True(t, strings.HasSuffix(got.FileName, ".html"))
}

func TestBackup_RestoresThroughTheImporterWithItsCover(t *testing.T) {
	// given a writer with one story and a stored cover
	fanficRepo := repository.NewMockFanficRepository(t)
	stored := storage.NewMockService(t)
	siteSettings := settings.NewMockService(t)
	userID := uuid.New()
	cover := storageengine.ObjectInfo{Key: "fanfics/lamps.webp"}
	whole := storyFixture(func(w *model.FanficWhole) {
		w.Status = model.FanficStatusComplete
		w.Cover.URL = "/uploads/fanfics/lamps.webp"
		w.Relations.Categories = []model.FanficCategory{{Name: "GOSICK", Kind: "media", MediaType: "anime"}}
		w.Chapters = []model.FanficChapter{{Title: "One", Body: "<p>Lit.</p>"}}
	})
	fanficRepo.EXPECT().ListIDsByAuthor(mock.Anything, userID).Return([]uuid.UUID{whole.ID}, nil)
	fanficRepo.EXPECT().LoadWhole(mock.Anything, whole.ID).Return(whole, nil)
	siteSettings.EXPECT().Get(mock.Anything, config.SettingSiteName).Return("fanfiction.moe")
	stored.EXPECT().Stat(mock.Anything, "fanfics/lamps.webp").Return(cover, nil)
	stored.EXPECT().Open(mock.Anything, cover).Return(io.NopCloser(strings.NewReader("RIFFwebp")), nil)
	svc := NewService(NewEngineManager(), fanfic.NewMockService(t), fanficRepo, stored, siteSettings)

	// when
	download, err := svc.Backup(context.Background(), userID)
	require.NoError(t, err)
	var out bytes.Buffer
	require.NoError(t, download.Write(&out))
	works, readErr := importengines.NewBackup().Read(context.Background(), importengine.Source{Filename: "backup.zip", Content: bytes.NewReader(out.Bytes()), Size: int64(out.Len())})

	// then
	require.NoError(t, readErr)
	assert.Equal(t, "application/zip", download.ContentType)
	assert.Contains(t, download.FileName, time.Now().UTC().Format("2006-01-02"))
	require.Len(t, works, 1)
	assert.Equal(t, "Lamps", works[0].Title)
	assert.Equal(t, []importengine.Fandom{{Name: "GOSICK", MediaType: "anime"}}, works[0].Fandoms)
	require.NotNil(t, works[0].Cover)
	restored, openErr := works[0].Cover.Open()
	require.NoError(t, openErr)
	coverBytes, coverErr := io.ReadAll(restored)
	require.NoError(t, coverErr)
	require.NoError(t, restored.Close())
	assert.Equal(t, "RIFFwebp", string(coverBytes))
	assert.Equal(t, int64(len("RIFFwebp")), works[0].Cover.Size)
}
