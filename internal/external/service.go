package external

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"fanfiction.moe/internal/logger"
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
		started := time.Now()
		logger.Ctx(ctx).Info().Str("media_type", mediaType).Msg("syncing outside title list")

		listings, err := s.manager.List(ctx, mediaType)
		if err != nil {
			errs = append(errs, fmt.Errorf("list %s: %w", mediaType, err))
			continue
		}

		changed, err := s.saveList(ctx, mediaType, listings)
		total += changed
		if err != nil {
			errs = append(errs, fmt.Errorf("save %s list: %w", mediaType, err))
			continue
		}

		logger.Ctx(ctx).Info().Str("media_type", mediaType).Int("listed", len(listings)).Int("changed", changed).Dur("took", time.Since(started)).Msg("synced outside title list")
	}

	return total, errors.Join(errs...)
}

func (s *service) saveList(ctx context.Context, mediaType string, listings []spec.ExternalListing) (int, error) {
	changed := 0
	for chunk := range slices.Chunk(listings, listChunk) {
		saved, err := s.repo.UpsertListings(ctx, spec.ExternalListings{MediaType: mediaType, Listings: chunk})
		if err != nil {
			return changed, err
		}
		changed += saved
	}

	return changed, nil
}
