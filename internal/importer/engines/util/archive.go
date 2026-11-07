package util

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"

	"fanfiction.moe/internal/importer/engine"
)

type (
	Archive struct {
		files map[string]*zip.File
	}
)

var (
	zipSignature = []byte("PK\x03\x04")
)

func IsZip(src engine.Source) bool {
	head := make([]byte, len(zipSignature))
	n, _ := src.Content.ReadAt(head, 0)

	return bytes.Equal(head[:n], zipSignature)
}

func OpenArchive(src engine.Source) (*Archive, error) {
	reader, err := zip.NewReader(src.Content, src.Size)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	files := make(map[string]*zip.File, len(reader.File))
	for _, file := range reader.File {
		files[path.Clean(strings.TrimPrefix(file.Name, "/"))] = file
	}

	return &Archive{files: files}, nil
}

func (a *Archive) Has(name string) bool {
	_, ok := a.files[path.Clean(name)]

	return ok
}

func (a *Archive) Size(name string) int64 {
	file, ok := a.files[path.Clean(strings.TrimPrefix(name, "/"))]
	if !ok {
		return 0
	}

	return int64(file.UncompressedSize64)
}

func (a *Archive) Open(name string) (io.ReadCloser, error) {
	file, ok := a.files[path.Clean(strings.TrimPrefix(name, "/"))]
	if !ok {
		return nil, fmt.Errorf("%w: %s is missing", engine.ErrUnreadable, name)
	}

	opened, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnreadable, err)
	}

	return opened, nil
}

func (a *Archive) Read(name string, read func(r io.Reader) error) error {
	opened, err := a.Open(name)
	if err != nil {
		return err
	}
	defer func() {
		_ = opened.Close()
	}()

	return read(opened)
}

func (a *Archive) StartsWith(name string, prefix string) bool {
	opened, err := a.Open(name)
	if err != nil {
		return false
	}
	defer func() {
		_ = opened.Close()
	}()

	head := make([]byte, len(prefix))
	n, _ := io.ReadFull(opened, head)

	return string(head[:n]) == prefix
}
