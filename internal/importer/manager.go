package importer

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/importer/engine"
)

type (
	Manager struct {
		engines []engine.Engine
	}
)

func NewManager(candidates ...engine.Engine) *Manager {
	return &Manager{engines: candidates}
}

func (m *Manager) Read(ctx context.Context, src engine.Source) ([]engine.Work, string, error) {
	for _, candidate := range m.engines {
		if !candidate.Accepts(src) {
			continue
		}

		works, err := candidate.Read(ctx, src)
		if err != nil {
			return nil, candidate.Name(), fmt.Errorf("%s: %w", candidate.Name(), err)
		}

		return works, candidate.Name(), nil
	}

	return nil, "", engine.ErrUnsupported
}
