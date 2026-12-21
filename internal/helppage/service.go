package helppage

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

type (
	Service struct {
		pages fs.FS
	}
)

const (
	extension = ".md"
)

func NewService(pages fs.FS) *Service {
	return &Service{pages: pages}
}

func (s *Service) Page(slug string) ([]byte, error) {
	if slug == "" || strings.ContainsAny(slug, `/\.`) {
		return nil, ErrNotFound
	}

	text, err := fs.ReadFile(s.pages, slug+extension)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read help page %s: %w", slug, err)
	}

	return text, nil
}
