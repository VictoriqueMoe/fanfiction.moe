package engine

import (
	"context"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	Engine interface {
		MediaType() string
		List(ctx context.Context) ([]spec.ExternalListing, error)
		Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error)
		FetchCharacters(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error)
	}
)
