package engines

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"

	"fanfiction.moe/internal/importer/engine"
)

const (
	maxArchiveEntries   = 4000
	maxEntryBytes       = 24 << 20
	maxArchiveBytes     = 96 << 20
	maxCompressionRatio = 200
)

type (
	archive struct {
		reader *zip.Reader
		files  map[string]*zip.File
		read   int64
	}
)

func isZip(data []byte) bool {
	return bytes.HasPrefix(data, []byte("PK\x03\x04"))
}

func openArchive(data []byte) (*archive, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}
	if len(reader.File) > maxArchiveEntries {
		return nil, engine.ErrTooLarge
	}

	files := make(map[string]*zip.File, len(reader.File))
	for _, file := range reader.File {
		files[path.Clean(strings.TrimPrefix(file.Name, "/"))] = file
	}

	return &archive{reader: reader, files: files}, nil
}

func (a *archive) has(name string) bool {
	_, ok := a.files[path.Clean(name)]

	return ok
}

func (a *archive) readFile(name string) ([]byte, error) {
	file, ok := a.files[path.Clean(strings.TrimPrefix(name, "/"))]
	if !ok {
		return nil, fmt.Errorf("%w: %s is missing", engine.ErrUnreadable, name)
	}

	if file.UncompressedSize64 > maxEntryBytes {
		return nil, engine.ErrTooLarge
	}
	if file.CompressedSize64 > 0 && file.UncompressedSize64/file.CompressedSize64 > maxCompressionRatio {
		return nil, engine.ErrTooLarge
	}

	opened, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}
	defer func() {
		_ = opened.Close()
	}()

	data, err := io.ReadAll(io.LimitReader(opened, maxEntryBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}
	if len(data) > maxEntryBytes {
		return nil, engine.ErrTooLarge
	}

	a.read += int64(len(data))
	if a.read > maxArchiveBytes {
		return nil, engine.ErrTooLarge
	}

	return data, nil
}
