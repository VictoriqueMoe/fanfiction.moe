package model

import (
	"time"

	"fanfiction.moe/internal/config"
)

type (
	StoredFile struct {
		Key       string
		Backend   config.StorageBackend
		Location  string
		Size      int64
		CreatedAt time.Time
		Fallback  bool
	}
)
