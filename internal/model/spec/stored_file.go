package spec

import (
	"fanfiction.moe/internal/config"
)

type (
	NewStoredFile struct {
		Key      string
		Backend  config.StorageBackend
		Location string
		Size     int64
	}

	StoredFileKey struct {
		Key string
	}

	StoredFileKeys struct {
		Keys []string
	}

	StoredFileLocations struct {
		Backend   config.StorageBackend
		Keys      []string
		Locations []string
	}

	StoredFilePrefix struct {
		Prefix string
	}
)
