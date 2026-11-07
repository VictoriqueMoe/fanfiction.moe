package engine

import (
	"context"

	"fanfiction.moe/internal/model/spec"
)

type (
	Engine interface {
		MediaType() string
		List(ctx context.Context) ([]spec.ExternalListing, error)
	}
)
