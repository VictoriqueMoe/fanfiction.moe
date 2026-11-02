package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/storage/engine"
)

const (
	rollbackTimeout = 30 * time.Second
	deleteAttempts  = 3
)

type (
	Service interface {
		Stat(ctx context.Context, key string) (engine.ObjectInfo, error)
		Open(ctx context.Context, info engine.ObjectInfo, rng *engine.ByteRange) (io.ReadCloser, error)
		Fetch(ctx context.Context, info engine.ObjectInfo, localPath string) error
		Store(ctx context.Context, key string, localPath string) error
		Delete(ctx context.Context, keys ...string) error
	}

	service struct {
		active engine.Engine
		repo   repository.StoredFileRepository
	}

	backendObjects struct {
		keys      []string
		locations []string
	}
)

func NewService(active engine.Engine, repo repository.StoredFileRepository) Service {
	return &service{active: active, repo: repo}
}

func (s *service) engineFor(backend config.StorageBackend) (engine.Engine, error) {
	if backend != s.active.ID() {
		return nil, fmt.Errorf("%w: %q", ErrBackendUnavailable, backend)
	}

	return s.active, nil
}

func (s *service) Stat(ctx context.Context, key string) (engine.ObjectInfo, error) {
	if err := engine.ValidateKey(key); err != nil {
		return engine.ObjectInfo{}, err
	}

	row, err := s.repo.Get(ctx, spec.StoredFileKey{Key: key})
	if err != nil {
		return engine.ObjectInfo{}, err
	}

	if row == nil {
		return engine.ObjectInfo{}, fmt.Errorf("%w: %s", engine.ErrNotFound, key)
	}

	owner, err := s.engineFor(row.Backend)
	if err != nil {
		return engine.ObjectInfo{}, err
	}

	info, err := owner.Head(ctx, row.Location)
	if err != nil {
		return engine.ObjectInfo{}, err
	}

	info.Key = key
	info.Location = row.Location

	return info, nil
}

func (s *service) Open(ctx context.Context, info engine.ObjectInfo, rng *engine.ByteRange) (io.ReadCloser, error) {
	owner, err := s.engineFor(info.Backend)
	if err != nil {
		return nil, err
	}

	return owner.Get(ctx, info.Location, rng)
}

func (s *service) Fetch(ctx context.Context, info engine.ObjectInfo, localPath string) error {
	body, err := s.Open(ctx, info, nil)
	if err != nil {
		return err
	}
	defer body.Close()

	out, err := os.Create(filepath.Clean(localPath))
	if err != nil {
		return fmt.Errorf("create %s: %w", localPath, err)
	}

	if _, err := io.Copy(out, body); err != nil {
		_ = out.Close()
		_ = os.Remove(localPath)

		return fmt.Errorf("fetch %s: %w", info.Key, err)
	}

	if err := out.Close(); err != nil {
		_ = os.Remove(localPath)

		return fmt.Errorf("close %s: %w", localPath, err)
	}

	return nil
}

func (s *service) Store(ctx context.Context, key string, localPath string) error {
	info, err := os.Stat(localPath)
	if err != nil {
		return fmt.Errorf("stat %s: %w", localPath, err)
	}

	previous, err := s.repo.Get(ctx, spec.StoredFileKey{Key: key})
	if err != nil {
		return err
	}

	location, err := s.active.PutFile(ctx, key, localPath)
	if err != nil {
		return err
	}

	stored := spec.NewStoredFile{Key: key, Backend: s.active.ID(), Location: location, Size: info.Size()}
	if err := s.repo.Upsert(ctx, stored); err != nil {
		return errors.Join(err, s.rollBack(ctx, key, location))
	}

	if previous != nil && (previous.Backend != s.active.ID() || previous.Location != location) {
		s.deleteSuperseded(ctx, previous.Backend, key, previous.Location)
	}

	return nil
}

func (s *service) Delete(ctx context.Context, keys ...string) error {
	pending := keys
	var errs []error

	for range deleteAttempts {
		if len(pending) == 0 {
			break
		}

		raced, err := s.deletePass(ctx, pending)
		if err != nil {
			errs = append(errs, err)
		}

		pending = raced
	}

	if len(pending) > 0 {
		errs = append(errs, fmt.Errorf("%w: %v", ErrDeleteRaced, pending))
	}

	return errors.Join(errs...)
}

func (s *service) deletePass(ctx context.Context, keys []string) ([]string, error) {
	rows, err := s.repo.ListByKeys(ctx, spec.StoredFileKeys{Keys: keys})
	if err != nil {
		return nil, err
	}

	byBackend := make(map[config.StorageBackend]*backendObjects)
	for _, row := range rows {
		objects, ok := byBackend[row.Backend]
		if !ok {
			objects = new(backendObjects)
			byBackend[row.Backend] = objects
		}

		objects.keys = append(objects.keys, row.Key)
		objects.locations = append(objects.locations, row.Location)
	}

	var raced []string
	var errs []error
	for backend, objects := range byBackend {
		owner, err := s.engineFor(backend)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		if err := owner.Delete(ctx, objects.locations...); err != nil {
			errs = append(errs, err)
			continue
		}

		deleted, err := s.repo.DeleteAt(ctx, spec.StoredFileLocations{Backend: backend, Keys: objects.keys, Locations: objects.locations})
		if err != nil {
			errs = append(errs, err)
			continue
		}

		raced = append(raced, notDeleted(objects.keys, deleted)...)
	}

	return raced, errors.Join(errs...)
}

func notDeleted(keys []string, deleted []string) []string {
	gone := make(map[string]struct{}, len(deleted))
	for _, key := range deleted {
		gone[key] = struct{}{}
	}

	var remaining []string
	for _, key := range keys {
		if _, ok := gone[key]; !ok {
			remaining = append(remaining, key)
		}
	}

	return remaining
}

func (s *service) rollBack(ctx context.Context, key string, location string) error {
	rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
	defer cancel()

	if err := s.active.Delete(rollbackCtx, location); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("key", key).Str("location", location).Str("backend", string(s.active.ID())).Msg("stored object is stranded: no registry row points at it and deleting it failed")

		return fmt.Errorf("roll back stored object: %w", err)
	}

	return nil
}

func (s *service) deleteSuperseded(ctx context.Context, backend config.StorageBackend, key string, location string) {
	owner, err := s.engineFor(backend)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("key", key).Str("location", location).Str("backend", string(backend)).Msg("cannot remove superseded copy of a re-stored file")

		return
	}

	if err := owner.Delete(ctx, location); err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("key", key).Str("location", location).Str("backend", string(backend)).Msg("failed to remove superseded copy of a re-stored file")
	}
}
