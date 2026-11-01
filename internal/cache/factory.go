package cache

import (
	"fanfiction.moe/internal/cache/engine"
	"fanfiction.moe/internal/cache/engines"
)

func New() *Manager {
	return NewManager(newEngines()...)
}

func newEngines() []engine.Engine {
	return []engine.Engine{
		engines.NewValkey(),
		engines.NewInMemory(0),
	}
}
