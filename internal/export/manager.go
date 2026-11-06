package export

import (
	"io"
	"sync"
	"time"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/export/engine"
)

type (
	Manager struct {
		factory *EngineFactory
		mu      sync.Mutex
		engines map[engine.Format]engine.Engine
	}
)

func NewEngineManager() *Manager {
	return &Manager{factory: NewEngineFactory(), engines: map[engine.Format]engine.Engine{}}
}

func (m *Manager) Story(format engine.Format, story dto.StoryDownload, now time.Time) (*Download, error) {
	writer, err := m.forFormat(format)
	if err != nil {
		return nil, err
	}

	return &Download{
		FileName:    FileName(story.SiteName, story.Title, now, writer.Extension()),
		ContentType: writer.ContentType(),
		Reads:       len(story.Chapters),
		Write: func(w io.Writer) error {
			return writer.WriteStory(w, story)
		},
	}, nil
}

func (m *Manager) forFormat(format engine.Format) (engine.Engine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.engines[format]; ok {
		return existing, nil
	}

	created, err := m.factory.Create(format)
	if err != nil {
		return nil, err
	}

	m.engines[format] = created

	return created, nil
}
