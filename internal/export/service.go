package export

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/export/engine"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/logger"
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
		Reads       int
		Write       func(w io.Writer) error
	}

	service struct {
		engines     *EngineManager
		fanficSvc   fanfic.Service
		storageSvc  storage.Service
		settingsSvc settings.Service
	}
)

func NewService(engines *EngineManager, fanficSvc fanfic.Service, storageSvc storage.Service, settingsSvc settings.Service) Service {
	return &service{engines: engines, fanficSvc: fanficSvc, storageSvc: storageSvc, settingsSvc: settingsSvc}
}

func (s *service) Story(ctx context.Context, viewerID, storyID uuid.UUID, format engine.Format) (*Download, error) {
	writer, err := s.engines.Engine(format)
	if err != nil {
		return nil, err
	}

	story, err := s.fanficSvc.StoryForDownload(ctx, storyID, viewerID)
	if err != nil {
		return nil, err
	}

	return &Download{
		FileName:    FileName(story.SiteName, story.Title, time.Now(), writer.Extension()),
		ContentType: writer.ContentType(),
		Reads:       len(story.Chapters),
		Write: func(w io.Writer) error {
			return writer.WriteStory(w, *story)
		},
	}, nil
}

func (s *service) Backup(ctx context.Context, userID uuid.UUID) (*Download, error) {
	stories, err := s.fanficSvc.BackupStories(ctx, userID)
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

	reader, err := s.storageSvc.Open(ctx, info, nil)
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
