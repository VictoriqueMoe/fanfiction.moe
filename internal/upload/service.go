package upload

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fanfiction.moe/internal/authctx"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/media"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage"

	"github.com/google/uuid"
)

const (
	stagingDirName = ".staging"
)

var (
	deleteRetryDelays = []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second, 15 * time.Second, 30 * time.Second}

	AllowedImageTypes = map[string]string{
		"image/png":  ".png",
		"image/jpeg": ".jpg",
		"image/gif":  ".gif",
		"image/webp": ".webp",
	}
)

type (
	Service interface {
		SaveFile(ctx context.Context, subDir string, filename string, reader io.Reader) (string, error)
		SaveImage(ctx context.Context, subDir string, id uuid.UUID, fileSize int64, maxSize int64, reader io.Reader) (string, error)
		SaveAttachment(ctx context.Context, subDir string, filename string, fileSize int64, reader io.Reader, isSpoiler bool, record AddFn) (*dto.MediaResponse, error)
		Delete(urlPaths ...string)
		DeleteByPrefix(ctx context.Context, subDir string, prefix string) error
		CleanStaging(olderThan time.Duration) (int, error)
		Stage(filename string, reader io.Reader) (string, error)
		Discard(localPath string)
	}

	AddFn func(mediaURL, filename string) (int64, error)

	service struct {
		settingsSvc settings.Service
		storageSvc  storage.Service
		storedFiles repository.StoredFileRepository
		mediaProc   *media.Processor
		liveStaging sync.Map
		userQueues  userQueues
	}
)

func NewService(settingsSvc settings.Service, storageSvc storage.Service, storedFiles repository.StoredFileRepository, mediaProc *media.Processor) Service {
	return &service{
		settingsSvc: settingsSvc,
		storageSvc:  storageSvc,
		storedFiles: storedFiles,
		mediaProc:   mediaProc,
		userQueues:  userQueues{entries: map[uuid.UUID]*userQueue{}, admitted: map[uuid.UUID]int{}},
	}
}

func (s *service) SaveFile(ctx context.Context, subDir string, filename string, reader io.Reader) (string, error) {
	staged, err := s.Stage(filename, reader)
	if err != nil {
		return "", err
	}
	defer s.Discard(staged)

	return s.store(ctx, subDir, staged)
}

func (s *service) store(ctx context.Context, subDir string, localPath string) (string, error) {
	key := subDir + "/" + filepath.Base(localPath)
	if err := s.storageSvc.Store(ctx, key, localPath); err != nil {
		return "", fmt.Errorf("store %s: %w", key, err)
	}

	return urlPrefix + key, nil
}

func (s *service) Discard(localPath string) {
	dir := filepath.Dir(localPath)
	if filepath.Base(filepath.Dir(dir)) != stagingDirName {
		logger.Log.Error().Str("path", localPath).Msg("refusing to discard a path outside the upload staging area")

		return
	}

	s.liveStaging.Delete(dir)

	if err := os.RemoveAll(dir); err != nil {
		logger.Log.Warn().Err(err).Str("dir", dir).Msg("failed to remove staged upload, the staging sweep will retry")
	}
}

func (s *service) stageImage(ctx context.Context, subDir string, id uuid.UUID, fileSize int64, maxSize int64, reader io.Reader) (string, error) {
	if fileSize > maxSize {
		return "", fmt.Errorf("%w: file size %dMB exceeds maximum %dMB", ErrFileTooLarge, fileSize/(1024*1024), maxSize/(1024*1024))
	}

	sniffed, wrapped, err := DetectContentType(reader)
	if err != nil {
		return "", err
	}

	ext, ok := AllowedImageTypes[sniffed]
	if !ok {
		return "", ErrInvalidFileType
	}

	prefix := fmt.Sprintf("%s_", id.String())
	if err := s.DeleteByPrefix(ctx, subDir, prefix); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("%s_%d%s", id.String(), time.Now().UnixMilli(), ext)

	return s.Stage(filename, wrapped)
}

func (s *service) admit(ctx context.Context, userID uuid.UUID) (func(), error) {
	limit := s.settingsSvc.GetInt(ctx, config.SettingMaxQueuedUploadsPerUser) + s.settingsSvc.GetInt(ctx, config.SettingMaxWaitingUploadsPerUser)

	leave, ok := s.userQueues.admit(userID, limit)
	if !ok {
		return nil, ErrTooManyUploads
	}

	return leave, nil
}

func (s *service) SaveImage(ctx context.Context, subDir string, id uuid.UUID, fileSize int64, maxSize int64, reader io.Reader) (string, error) {
	if userID, ok := authctx.UserID(ctx); ok {
		leave, err := s.admit(ctx, userID)
		if err != nil {
			return "", err
		}
		defer leave()
	}

	staged, err := s.stageImage(ctx, subDir, id, fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}
	defer s.Discard(staged)

	maxPixels := s.settingsSvc.GetInt(ctx, config.SettingMaxImagePixels)
	if err := media.CheckImageFileBounds(staged, maxPixels); err != nil {
		return "", err
	}

	if s.mediaProc == nil {
		return s.store(ctx, subDir, staged)
	}

	encoded, err := s.encodeImage(ctx, subDir, staged)
	if err != nil {
		return "", err
	}

	return s.store(ctx, subDir, encoded)
}

func (s *service) SaveAttachment(ctx context.Context, subDir string, filename string, fileSize int64, reader io.Reader, isSpoiler bool, record AddFn) (*dto.MediaResponse, error) {
	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))

	urlPath, err := s.SaveImage(ctx, subDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return nil, err
	}

	safeName := media.SafeFilename(filename)

	rowID, err := record(urlPath, safeName)
	if err != nil {
		s.Delete(urlPath)

		return nil, err
	}

	return &dto.MediaResponse{
		ID:        int(rowID),
		MediaURL:  urlPath,
		Filename:  safeName,
		IsSpoiler: isSpoiler,
	}, nil
}

func (s *service) encodeImage(ctx context.Context, subDir string, staged string) (string, error) {
	job := media.Job{InputPath: staged}
	switch subDir {
	case "avatars":
		job.MaxWidth = media.AvatarMaxWidth
		job.MaxHeight = media.AvatarMaxHeight
		job.Quality = media.AvatarQuality
		job.SquareCrop = true
	case "banners":
		job.MaxWidth = media.BannerMaxWidth
		job.MaxHeight = media.BannerMaxHeight
		job.Quality = media.BannerQuality
	}

	return s.runJob(ctx, job)
}

func (s *service) runJob(ctx context.Context, job media.Job) (string, error) {
	if userID, ok := authctx.UserID(ctx); ok {
		leave, err := s.userQueues.enter(ctx, userID, s.settingsSvc.GetInt(ctx, config.SettingMaxQueuedUploadsPerUser))
		if err != nil {
			return "", err
		}
		defer leave()
	}

	result := make(chan string, 1)
	errCh := make(chan error, 1)
	job.Callback = func(outputPath string) {
		result <- outputPath
	}
	job.ErrorCallback = func(encErr error) {
		errCh <- encErr
	}
	s.mediaProc.Enqueue(job)

	select {
	case outputPath := <-result:
		return outputPath, nil
	case encErr := <-errCh:
		return "", encErr
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s *service) Delete(urlPaths ...string) {
	for _, urlPath := range urlPaths {
		if err := s.delete(urlPath); err != nil {
			s.retryDelete(urlPath, err)
		}
	}
}

func (s *service) retryDelete(urlPath string, first error) {
	go func() {
		for _, delay := range deleteRetryDelays {
			time.Sleep(delay)

			if err := s.delete(urlPath); err == nil {
				logger.Log.Debug().Str("path", urlPath).Msg("deleted upload on retry")

				return
			}
		}

		logger.Log.Error().Err(first).Str("path", urlPath).Msg("failed to delete upload after retries")
	}()
}

func (s *service) delete(urlPath string) error {
	key, ok := keyFromURL(urlPath)
	if !ok {
		return nil
	}

	if err := s.storageSvc.Delete(context.Background(), key); err != nil {
		return fmt.Errorf("delete file: %w", err)
	}

	return nil
}

func (s *service) DeleteByPrefix(ctx context.Context, subDir string, prefix string) error {
	rows, err := s.storedFiles.ListByPrefix(ctx, spec.StoredFilePrefix{Prefix: subDir + "/" + prefix})
	if err != nil {
		return fmt.Errorf("list stored files: %w", err)
	}

	urlPaths := make([]string, 0, len(rows))
	for _, row := range rows {
		urlPaths = append(urlPaths, urlPrefix+row.Key)
	}

	s.Delete(urlPaths...)

	return nil
}

func (s *service) CleanStaging(olderThan time.Duration) (int, error) {
	root := filepath.Join(s.settingsSvc.Get(context.Background(), config.SettingUploadDir), stagingDirName)

	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}

	if err != nil {
		return 0, fmt.Errorf("read staging directory: %w", err)
	}

	cutoff := time.Now().Add(-olderThan)

	removed := 0
	var errs []error
	for _, entry := range entries {
		info, err := entry.Info()
		if errors.Is(err, os.ErrNotExist) {
			continue
		}

		if err != nil {
			errs = append(errs, err)
			continue
		}

		dir := filepath.Join(root, entry.Name())
		if _, live := s.liveStaging.Load(dir); live || info.ModTime().After(cutoff) {
			continue
		}

		if err := os.RemoveAll(dir); err != nil {
			errs = append(errs, err)
			continue
		}

		removed++
	}

	return removed, errors.Join(errs...)
}

func (s *service) newStagingDir() (string, error) {
	root := filepath.Join(s.settingsSvc.Get(context.Background(), config.SettingUploadDir), stagingDirName)
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", fmt.Errorf("create staging directory: %w", err)
	}

	dir, err := os.MkdirTemp(root, "upload-")
	if err != nil {
		return "", fmt.Errorf("create staging directory: %w", err)
	}

	s.liveStaging.Store(dir, struct{}{})

	return dir, nil
}

func (s *service) Stage(filename string, reader io.Reader) (string, error) {
	dir, err := s.newStagingDir()
	if err != nil {
		return "", err
	}

	name := filepath.Base(filename)
	staged := filepath.Join(dir, name)

	root, err := os.OpenRoot(dir)
	if err != nil {
		s.Discard(staged)

		return "", fmt.Errorf("open staging directory: %w", err)
	}

	dst, err := root.Create(name)
	_ = root.Close()
	if err != nil {
		s.Discard(staged)

		return "", fmt.Errorf("create file: %w", err)
	}

	if _, err := io.Copy(dst, reader); err != nil {
		_ = dst.Close()
		s.Discard(staged)

		return "", fmt.Errorf("write file: %w", err)
	}

	if err := dst.Close(); err != nil {
		s.Discard(staged)

		return "", fmt.Errorf("close file: %w", err)
	}

	return staged, nil
}

func DetectContentType(reader io.Reader) (string, io.Reader, error) {
	buf := make([]byte, 512)
	n, err := io.ReadFull(reader, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && err != io.EOF {
		return "", nil, fmt.Errorf("read for sniff: %w", err)
	}
	peek := buf[:n]
	mt := http.DetectContentType(peek)
	if i := strings.Index(mt, ";"); i >= 0 {
		mt = strings.TrimSpace(mt[:i])
	}

	return mt, io.MultiReader(bytes.NewReader(peek), reader), nil
}
