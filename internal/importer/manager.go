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
	for _, cEngine := range m.engines {
		if !cEngine.Accepts(src) {
			continue
		}

		works, err := cEngine.Read(ctx, src)
		if err != nil {
			return nil, cEngine.Name(), fmt.Errorf("%s: %w", cEngine.Name(), err)
		}

		return works, cEngine.Name(), nil
	}

	return nil, "", engine.ErrUnsupported
}
