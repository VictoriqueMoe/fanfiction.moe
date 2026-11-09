package wikidata

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	Catalogue struct {
		MediaType string
		Parts     []Part
		Relations string
	}

	Engine struct {
		*Client

		catalogue Catalogue
	}
)

const (
	listParts = 10
)

func NewEngine(client *Client, catalogue Catalogue) *Engine {
	return &Engine{Client: client, catalogue: catalogue}
}

func TenParts(name string, kind model.ExternalKind, titles, series string) []Part {
	parts := make([]Part, 0, listParts+1)
	for digit := range listParts {
		parts = append(parts, Part{Name: name, Kind: kind, Query: fmt.Sprintf(titles, digit)})
	}

	return append(parts, Part{Name: name + " series", Kind: kind, Query: series})
}

func (e *Engine) MediaType() string {
	return e.catalogue.MediaType
}

func (e *Engine) List(ctx context.Context) ([]spec.ExternalListing, error) {
	return e.Listings(ctx, e.catalogue.Parts)
}

func (e *Engine) Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	return e.Entries(ctx, kind, ids, e.catalogue.Relations)
}
