package engines

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/storage/engine"

	"github.com/google/uuid"
)

type (
	Local struct {
		settingsSvc settings.Service
	}

	rangeReader struct {
		io.Reader
		io.Closer
	}
)

func NewLocal(settingsSvc settings.Service) *Local {
	return &Local{settingsSvc: settingsSvc}
}

func (l *Local) ID() config.StorageBackend {
	return config.StorageBackendLocal
}

func (l *Local) Get(ctx context.Context, location string, rng *engine.ByteRange) (io.ReadCloser, error) {
	key := location
	if err := engine.ValidateKey(key); err != nil {
		return nil, err
	}

	root, err := Root(l.settingsSvc.Get(ctx, config.SettingUploadDir))
	if err != nil {
		return nil, err
	}

	f, err := os.OpenInRoot(root, filepath.FromSlash(key))
	if err != nil {
		return nil, mapLocalError(err, key)
	}

	info, err := f.Stat()
	if err != nil {
		_ = f.Close()

		return nil, fmt.Errorf("stat %s: %w", key, err)
	}

	if info.IsDir() {
		_ = f.Close()

		return nil, fmt.Errorf("%w: %s", engine.ErrNotFound, key)
	}

	if rng == nil {
		return f, nil
	}

	if _, err := f.Seek(rng.Start, io.SeekStart); err != nil {
		_ = f.Close()

		return nil, fmt.Errorf("seek %s: %w", key, err)
	}

	return rangeReader{Reader: io.LimitReader(f, rng.Length()), Closer: f}, nil
}

func (l *Local) PutFile(ctx context.Context, key string, localPath string) (string, error) {
	dest, err := l.resolve(ctx, key)
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create directory: %w", err)
	}

	tmp := filepath.Join(dir, "."+filepath.Base(dest)+".tmp-"+uuid.NewString())
	if err := os.Link(localPath, tmp); err != nil {
		if err := copyFile(localPath, tmp); err != nil {
			_ = os.Remove(tmp)

			return "", err
		}
	}

	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)

		return "", fmt.Errorf("move into place: %w", err)
	}

	return key, nil
}

func (l *Local) Head(ctx context.Context, location string) (engine.ObjectInfo, error) {
	key := location
	fullPath, err := l.resolve(ctx, key)
	if err != nil {
		return engine.ObjectInfo{}, err
	}

	info, err := os.Stat(fullPath)
	if err != nil {
		return engine.ObjectInfo{}, mapLocalError(err, key)
	}

	if info.IsDir() {
		return engine.ObjectInfo{}, fmt.Errorf("%w: %s", engine.ErrNotFound, key)
	}

	return engine.ObjectInfo{Key: key, Location: key, Size: info.Size(), ModTime: info.ModTime(), Backend: l.ID()}, nil
}

func (l *Local) Delete(ctx context.Context, locations ...string) error {
	var errs []error
	for _, key := range locations {
		fullPath, err := l.resolve(ctx, key)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		if err := os.Remove(fullPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, fmt.Errorf("delete %s: %w", key, err))
		}
	}

	return errors.Join(errs...)
}

func (l *Local) resolve(ctx context.Context, key string) (string, error) {
	root, err := Root(l.settingsSvc.Get(ctx, config.SettingUploadDir))
	if err != nil {
		return "", err
	}

	return ResolvePath(root, key)
}

func mapLocalError(err error, key string) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s", engine.ErrNotFound, key)
	}

	return fmt.Errorf("%s: %w", key, err)
}

func copyFile(src string, dst string) error {
	in, err := os.Open(filepath.Clean(src))
	if err != nil {
		return fmt.Errorf("open source: %w", err)
	}
	defer in.Close()

	out, err := os.OpenFile(filepath.Clean(dst), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}

	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()

		return fmt.Errorf("write file: %w", err)
	}

	if err := out.Close(); err != nil {
		return fmt.Errorf("close file: %w", err)
	}

	return nil
}
