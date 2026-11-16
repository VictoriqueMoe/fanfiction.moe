package engine

import (
	"io"

	"fanfiction.moe/internal/dto"
)

type (
	Format string

	OpenPicture func(source string) (io.ReadCloser, error)

	Engine interface {
		Format() Format
		ContentType() string
		Extension() string
		WriteStory(w io.Writer, story dto.StoryDownload, open OpenPicture) error
	}
)

const (
	FormatHTML Format = "html"
	FormatEPUB Format = "epub"
)
