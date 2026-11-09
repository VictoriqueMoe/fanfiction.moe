package engine

import (
	"context"
	"io"
	"iter"
	"time"

	"fanfiction.moe/internal/config"
)

type (
	Engine interface {
		ID() config.StorageBackend
		Enabled() bool
		Get(ctx context.Context, location string) (io.ReadCloser, error)
		PutFile(ctx context.Context, key string, localPath string) (string, error)
		Head(ctx context.Context, location string) (ObjectInfo, error)
		Delete(ctx context.Context, locations ...string) error
		List(ctx context.Context, prefix string) iter.Seq2[ObjectInfo, error]
	}

	ObjectInfo struct {
		Key      string
		Location string
		Size     int64
		ModTime  time.Time
		Backend  config.StorageBackend
	}
)
