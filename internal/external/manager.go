package external

import (
	"context"
	"slices"

	"fanfiction.moe/internal/model/spec"
)

type (
	Manager struct {
		factory    *Factory
		mediaTypes []string
	}
)

func NewManager(factory *Factory) *Manager {
	types := factory.MediaTypes()
	slices.Sort(types)

	return &Manager{factory: factory, mediaTypes: types}
}

func (m *Manager) MediaTypes() []string {
	return m.mediaTypes
}

func (m *Manager) List(ctx context.Context, mediaType string) ([]spec.ExternalListing, error) {
	source, err := m.factory.Engine(mediaType)
	if err != nil {
		return nil, err
	}

	return source.List(ctx)
}
