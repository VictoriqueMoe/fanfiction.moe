package export

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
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
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"

	"github.com/google/uuid"
)

const (
	backupContentType = "application/zip"
	backupExtension   = "zip"
	backupTitle       = "backup"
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

	return s.exportManager.Story(format, s.storyDownload(ctx, whole), time.Now())
}

func (s *service) storyDownload(ctx context.Context, whole *model.FanficWhole) dto.StoryDownload {
	author := whole.Author.DisplayName
	if strings.TrimSpace(author) == "" {
		author = whole.Author.Username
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

	return story
}

func (s *service) backupStories(ctx context.Context, authorID uuid.UUID) ([]dto.BackupStory, error) {
	ids, err := s.fanficRepo.ListIDsByAuthor(ctx, authorID)
	if err != nil {
		return nil, err
	}

	stories := make([]dto.BackupStory, 0, len(ids))
	for _, id := range ids {
		whole, err := s.fanficRepo.LoadWhole(ctx, id)
		if err != nil {
			return nil, err
		}
		if whole == nil {
			continue
		}

		stories = append(stories, backupStory(whole))
	}

	return stories, nil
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

	if key, ok := strings.CutPrefix(whole.Cover.URL, "/uploads/"); ok && key != "" {
		story.CoverKey = key
		story.Cover = "covers/" + whole.ID.String() + path.Ext(key)
	}

	return story
}

func (s *service) Backup(ctx context.Context, userID uuid.UUID) (*Download, error) {
	stories, err := s.backupStories(ctx, userID)
	if err != nil {
		return nil, err
	}

	manifest := dto.BackupManifest{
		Format:     dto.BackupFormat,
		Version:    dto.BackupVersion,
		ExportedAt: time.Now().UTC().Format(time.RFC3339),
		Stories:    stories,
	}

	return &Download{
		FileName:    FileName(s.settingsSvc.Get(ctx, config.SettingSiteName), backupTitle, time.Now(), backupExtension),
		ContentType: backupContentType,
		Write: func(w io.Writer) error {
			return s.writeBackup(ctx, w, manifest)
		},
	}, nil
}

func (s *service) writeBackup(ctx context.Context, w io.Writer, manifest dto.BackupManifest) error {
	archive := zip.NewWriter(w)

	file, err := archive.Create(dto.BackupManifestName)
	if err != nil {
		return fmt.Errorf("add the manifest: %w", err)
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(manifest); err != nil {
		return fmt.Errorf("write the manifest: %w", err)
	}

	for _, story := range manifest.Stories {
		if story.CoverKey == "" {
			continue
		}

		if err := s.copyCover(ctx, archive, story); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("cover", story.CoverKey).Msg("backup: cover left out")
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
