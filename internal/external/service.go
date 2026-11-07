package external

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
)

type (
	Service interface {
		SyncTitleLists(ctx context.Context) (int, error)
	}

	service struct {
		repo    repository.ExternalRepository
		manager *Manager
	}
)

const (
	listChunk = 5000
)

func NewService(repo repository.ExternalRepository, manager *Manager) Service {
	return &service{repo: repo, manager: manager}
}

func (s *service) SyncTitleLists(ctx context.Context) (int, error) {
	total := 0
	var errs []error

	for _, mediaType := range s.manager.MediaTypes() {
		listings, err := s.manager.List(ctx, mediaType)
		if err != nil {
			errs = append(errs, fmt.Errorf("list %s: %w", mediaType, err))
			continue
		}

		for chunk := range slices.Chunk(listings, listChunk) {
			changed, err := s.repo.UpsertListings(ctx, spec.ExternalListings{MediaType: mediaType, Listings: chunk})
			if err != nil {
				errs = append(errs, fmt.Errorf("save %s list: %w", mediaType, err))
				break
			}
			total += changed
		}
	}

	return total, errors.Join(errs...)
}
