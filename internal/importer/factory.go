package importer

import (
	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/importer/engines"
)

func New() *Manager {
	return NewManager(newEngines()...)
}

func newEngines() []engine.Engine {
	return []engine.Engine{
		engines.NewBackup(),
		engines.NewAO3HTML(),
		engines.NewAO3EPUB(),
		engines.NewEPUB(),
		engines.NewDocx(),
		engines.NewODT(),
		engines.NewMarkdown(),
		engines.NewText(),
	}
}
