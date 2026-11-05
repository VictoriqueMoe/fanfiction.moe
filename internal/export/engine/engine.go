package engine

import (
	"io"

	"fanfiction.moe/internal/dto"
)

type (
	Format string

	Engine interface {
		Format() Format
		ContentType() string
		Extension() string
		WriteStory(w io.Writer, story dto.StoryDownload) error
	}
)

const (
	FormatHTML Format = "html"
	FormatEPUB Format = "epub"
)
