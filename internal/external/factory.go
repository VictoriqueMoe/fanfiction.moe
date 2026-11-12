package external

import (
	"fmt"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/external/engines/anime"
	"fanfiction.moe/internal/external/engines/books"
	"fanfiction.moe/internal/external/engines/comics"
	"fanfiction.moe/internal/external/engines/films"
	"fanfiction.moe/internal/external/engines/games"
	"fanfiction.moe/internal/external/engines/tv"
	"fanfiction.moe/internal/external/wikidata"
	"fanfiction.moe/internal/settings"
)

type (
	Factory struct {
		engines map[string]engine.Engine
	}
)

func New(settingsSvc settings.Service) *Manager {
	return NewManager(NewFactory(newEngines(settingsSvc)...))
}

func newEngines(settingsSvc settings.Service) []engine.Engine {
	wikidataClient := wikidata.New(wikidata.GatewayPause)

	return []engine.Engine{
		anime.New(settingsSvc),
		books.New(wikidataClient),
		comics.New(wikidataClient, settingsSvc),
		films.New(wikidataClient),
		games.New(wikidataClient),
		tv.New(),
	}
}

func NewFactory(candidates ...engine.Engine) *Factory {
	byType := make(map[string]engine.Engine, len(candidates))
	for _, candidate := range candidates {
		byType[candidate.MediaType()] = candidate
	}

	return &Factory{engines: byType}
}

func (f *Factory) Engine(mediaType string) (engine.Engine, error) {
	found, ok := f.engines[mediaType]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNoEngine, mediaType)
	}

	return found, nil
}

func (f *Factory) MediaTypes() []string {
	types := make([]string, 0, len(f.engines))
	for mediaType := range f.engines {
		types = append(types, mediaType)
	}

	return types
}
