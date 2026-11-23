package auth

import (
	"fmt"

	"fanfiction.moe/internal/auth/engine"
	"fanfiction.moe/internal/auth/engines"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
)

type (
	Factory struct {
		engines []engine.Engine
	}
)

func New(sessions repository.SessionRepository, settingsSvc settings.Service, disconnector Disconnector) *Manager {
	return NewManager(NewFactory(newEngines(sessions, settingsSvc)...), disconnector)
}

func newEngines(sessions repository.SessionRepository, settingsSvc settings.Service) []engine.Engine {
	return []engine.Engine{
		engines.NewSession(sessions, settingsSvc),
	}
}

func NewFactory(candidates ...engine.Engine) *Factory {
	return &Factory{engines: candidates}
}

func (f *Factory) Engines() []engine.Engine {
	return f.engines
}

func (f *Factory) Engine(name string) (engine.Engine, error) {
	for _, candidate := range f.engines {
		if candidate.Name() == name {
			return candidate, nil
		}
	}

	return nil, fmt.Errorf("%w: %s", ErrNoEngine, name)
}

func (f *Factory) Issuer() engine.Engine {
	return f.engines[0]
}
