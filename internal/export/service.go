package export

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"path"
	"strings"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/export/engine"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"

	"github.com/google/uuid"
)

const (
	backupContentType = "application/zip"
	backupExtension   = "zip"
	backupTitle       = "backup"
	backupPictureDir  = "pictures/"
	uploadPrefix      = "/uploads/"
	anonymousWriter   = "Anonymous"
)

type (
	Service interface {
		Story(ctx context.Context, viewerID, storyID uuid.UUID, format engine.Format) (*Download, error)
		Backup(ctx context.Context, userID uuid.UUID) (*Download, error)
	}

	Download struct {
		FileName    string
		ContentType string
		Write       func(w io.Writer) error
	}

	service struct {
		exportManager *Manager
		fanficSvc     fanfic.Service
		fanficRepo    repository.FanficRepository
		storageSvc    storage.Service
		settingsSvc   settings.Service
	}
)

func NewService(exportManager *Manager, fanficSvc fanfic.Service, fanficRepo repository.FanficRepository, storageSvc storage.Service, settingsSvc settings.Service) Service {
	return &service{exportManager: exportManager, fanficSvc: fanficSvc, fanficRepo: fanficRepo, storageSvc: storageSvc, settingsSvc: settingsSvc}
}

func (s *service) Story(ctx context.Context, viewerID, storyID uuid.UUID, format engine.Format) (*Download, error) {
	whole, err := s.fanficSvc.StoryForDownload(ctx, storyID, viewerID)
	if err != nil {
		return nil, err
	}

	return s.exportManager.Story(format, s.storyDownload(ctx, whole), time.Now(), s.pictureOpener(ctx))
}

func (s *service) pictureOpener(ctx context.Context) engine.OpenPicture {
	return func(source string) (io.ReadCloser, error) {
		reader, err := s.openStored(ctx, source)
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("picture", source).Msg("download: picture left out")
		}

		return reader, err
	}
}

func (s *service) openStored(ctx context.Context, source string) (io.ReadCloser, error) {
	key, ok := strings.CutPrefix(source, uploadPrefix)
	if !ok || key == "" {
		return nil, fmt.Errorf("%w: %s", ErrNotStored, source)
	}

	info, err := s.storageSvc.Stat(ctx, key)
	if err != nil {
		return nil, err
	}

	return s.storageSvc.Open(ctx, info)
}

func storyPictures(chapters []model.FanficChapter) []dto.DownloadPicture {
	var pictures []dto.DownloadPicture
	seen := map[string]bool{}

	for _, chapter := range chapters {
		_, sorted := richtext.SortPictures(chapter.Body, func(src string) bool {
			return strings.HasPrefix(src, uploadPrefix)
		})

		for _, source := range sorted.Kept {
			if seen[source] {
				continue
			}

			seen[source] = true
			name := path.Base(source)
			pictures = append(pictures, dto.DownloadPicture{Source: source, Name: name, MediaType: mime.TypeByExtension(path.Ext(name))})
		}
	}

	return pictures
}

func (s *service) storyDownload(ctx context.Context, whole *model.FanficWhole) dto.StoryDownload {
	author := whole.Author.DisplayName
	if strings.TrimSpace(author) == "" {
		author = whole.Author.Username
	}
	if author == "" {
		author = anonymousWriter
	}

	story := dto.StoryDownload{
		ID:          whole.ID,
		URL:         strings.TrimSuffix(s.settingsSvc.Get(ctx, config.SettingBaseURL), "/") + "/stories/" + whole.ID.String(),
		SiteName:    s.settingsSvc.Get(ctx, config.SettingSiteName),
		Title:       whole.Title,
		Author:      author,
		Summary:     whole.Summary,
		Notes:       whole.Notes,
		Rating:      whole.Rating,
		Language:    whole.Language,
		Complete:    whole.Status == model.FanficStatusComplete,
		Words:       whole.WordCount,
		Warnings:    whole.Relations.Warnings,
		Genres:      whole.Relations.Genres,
		Tags:        whole.Relations.Tags,
		UpdatedAt:   whole.UpdatedAt,
		Chapters:    make([]dto.DownloadChapter, 0, len(whole.Chapters)),
		Fandoms:     []string{},
		Characters:  []string{},
		PublishedAt: "",
	}
	if whole.PublishedAt != nil {
		story.PublishedAt = *whole.PublishedAt
	}

	for _, category := range whole.Relations.Categories {
		story.Fandoms = append(story.Fandoms, category.Name)
	}
	for _, character := range whole.Relations.Characters {
		story.Characters = append(story.Characters, character.Name)
	}
	for _, chapter := range whole.Chapters {
		story.Chapters = append(story.Chapters, dto.DownloadChapter{Title: chapter.Title, Body: chapter.Body, NotesBefore: chapter.NotesBefore, NotesAfter: chapter.NotesAfter})
	}
	story.Pictures = storyPictures(whole.Chapters)

	return story
}

func (s *service) writeManifest(ctx context.Context, w io.Writer, ids []uuid.UUID, exportedAt string) ([]dto.BackupStory, error) {
	format, err := json.Marshal(dto.BackupFormat)
	if err != nil {
		return nil, err
	}
	stamp, err := json.Marshal(exportedAt)
	if err != nil {
		return nil, err
	}

	if _, err := fmt.Fprintf(w, "{\n  \"format\": %s,\n  \"version\": %d,\n  \"exported_at\": %s,\n  \"stories\": [", format, dto.BackupVersion, stamp); err != nil {
		return nil, err
	}

	var files []dto.BackupStory
	separator := "\n    "
	for _, id := range ids {
		whole, err := s.fanficRepo.LoadWhole(ctx, id)
		if err != nil {
			return nil, err
		}
		if whole == nil {
			continue
		}

		story := backupStory(whole)
		encoded, err := json.MarshalIndent(story, "    ", "  ")
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(w, separator); err != nil {
			return nil, err
		}
		if _, err := w.Write(encoded); err != nil {
			return nil, err
		}

		separator = ",\n    "
		files = append(files, dto.BackupStory{Cover: story.Cover, CoverKey: story.CoverKey, Pictures: story.Pictures})
	}

	if _, err := io.WriteString(w, "\n  ]\n}\n"); err != nil {
		return nil, err
	}

	return files, nil
}

func backupStory(whole *model.FanficWhole) dto.BackupStory {
	story := dto.BackupStory{
		Title:         whole.Title,
		Summary:       whole.Summary,
		Notes:         whole.Notes,
		Rating:        whole.Rating,
		Language:      whole.Language,
		Status:        whole.Status,
		IsOneshot:     whole.IsOneshot,
		Visibility:    whole.Visibility,
		AllowDownload: whole.AllowDownload,
		Anonymous:     whole.Anonymous,
		Categories:    make([]dto.BackupCategory, 0, len(whole.Relations.Categories)),
		Characters:    make([]dto.BackupCharacter, 0, len(whole.Relations.Characters)),
		Chapters:      make([]dto.BackupChapter, 0, len(whole.Chapters)),
		UpdatedAt:     whole.UpdatedAt,
	}
	if whole.PublishedAt != nil {
		story.PublishedAt = *whole.PublishedAt
	}
	if len(whole.Relations.Warnings) > 0 {
		story.Warnings = whole.Relations.Warnings
	}
	if len(whole.Relations.Genres) > 0 {
		story.Genres = whole.Relations.Genres
	}
	if len(whole.Relations.Tags) > 0 {
		story.Tags = whole.Relations.Tags
	}

	names := make(map[uuid.UUID]string, len(whole.Relations.Categories))
	for _, category := range whole.Relations.Categories {
		names[category.ID] = category.Name
		story.Categories = append(story.Categories, dto.BackupCategory{Name: category.Name, Kind: category.Kind, MediaType: category.MediaType})
	}

	characterNames := make(map[uuid.UUID]string, len(whole.Relations.Characters))
	for _, character := range whole.Relations.Characters {
		characterNames[character.ID] = character.Name

		backup := dto.BackupCharacter{Name: character.Name, IsOriginal: character.IsOriginal}
		if character.CategoryID != nil {
			backup.Category = names[*character.CategoryID]
		}

		story.Characters = append(story.Characters, backup)
	}

	for _, pairing := range whole.Relations.Pairings {
		backup := dto.BackupPairing{Kind: string(pairing.Kind), Side: pairing.Side}
		for _, id := range pairing.CharacterIDs {
			backup.Characters = append(backup.Characters, characterNames[id])
		}

		story.Pairings = append(story.Pairings, backup)
	}

	for _, chapter := range whole.Chapters {
		story.Chapters = append(story.Chapters, dto.BackupChapter{Title: chapter.Title, Body: chapter.Body, NotesBefore: chapter.NotesBefore, NotesAfter: chapter.NotesAfter})
	}

	for _, picture := range storyPictures(whole.Chapters) {
		story.Pictures = append(story.Pictures, dto.BackupPicture{Source: picture.Source, File: backupPictureDir + picture.Name})
	}

	if key, ok := strings.CutPrefix(whole.Cover.URL, "/uploads/"); ok && key != "" {
		story.CoverKey = key
		story.Cover = "covers/" + whole.ID.String() + path.Ext(key)
		story.CoverCaption = whole.CoverCaption
	}

	return story
}

func (s *service) Backup(ctx context.Context, userID uuid.UUID) (*Download, error) {
	ids, err := s.fanficRepo.ListIDsByAuthor(ctx, userID)
	if err != nil {
		return nil, err
	}

	exportedAt := time.Now().UTC().Format(time.RFC3339)

	return &Download{
		FileName:    FileName(s.settingsSvc.Get(ctx, config.SettingSiteName), backupTitle, time.Now(), backupExtension),
		ContentType: backupContentType,
		Write: func(w io.Writer) error {
			return s.writeBackup(ctx, w, ids, exportedAt)
		},
	}, nil
}

func (s *service) writeBackup(ctx context.Context, w io.Writer, ids []uuid.UUID, exportedAt string) error {
	archive := zip.NewWriter(w)

	file, err := archive.Create(dto.BackupManifestName)
	if err != nil {
		return fmt.Errorf("add the manifest: %w", err)
	}

	stories, err := s.writeManifest(ctx, file, ids, exportedAt)
	if err != nil {
		return fmt.Errorf("write the manifest: %w", err)
	}

	for _, story := range stories {
		if story.CoverKey == "" {
			continue
		}

		if err := s.copyCover(ctx, archive, story); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("cover", story.CoverKey).Msg("backup: cover left out")
		}
	}

	copied := map[string]bool{}
	for _, story := range stories {
		for _, picture := range story.Pictures {
			if copied[picture.File] {
				continue
			}

			copied[picture.File] = true
			if err := s.copyPicture(ctx, archive, picture); err != nil {
				logger.Ctx(ctx).Warn().Err(err).Str("picture", picture.Source).Msg("backup: picture left out")
			}
		}
	}

	if err := archive.Close(); err != nil {
		return fmt.Errorf("close the backup: %w", err)
	}

	return nil
}

func (s *service) copyCover(ctx context.Context, archive *zip.Writer, story dto.BackupStory) error {
	info, err := s.storageSvc.Stat(ctx, story.CoverKey)
	if err != nil {
		return err
	}

	reader, err := s.storageSvc.Open(ctx, info)
	if err != nil {
		return err
	}
	defer func() {
		_ = reader.Close()
	}()

	file, err := archive.Create(story.Cover)
	if err != nil {
		return err
	}

	_, err = io.Copy(file, reader)

	return err
}

func (s *service) copyPicture(ctx context.Context, archive *zip.Writer, picture dto.BackupPicture) error {
	reader, err := s.openStored(ctx, picture.Source)
	if err != nil {
		return err
	}
	defer func() {
		_ = reader.Close()
	}()

	file, err := archive.Create(picture.File)
	if err != nil {
		return err
	}

	_, err = io.Copy(file, reader)

	return err
}
