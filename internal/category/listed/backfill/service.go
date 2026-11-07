package backfill

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/repository"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type (
	Service interface {
		Fill(ctx context.Context) (int, error)
	}

	service struct {
		repo   repository.ListedRepository
		listed listed.Service
	}
)

const (
	batchSize = 50
)

func NewService(repo repository.ListedRepository, listedSvc listed.Service) Service {
	return &service{repo: repo, listed: listedSvc}
}

func (s *service) Fill(ctx context.Context) (int, error) {
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		total int
		errs  []error
	)

	for _, kind := range model.ExternalKinds {
		wg.Go(func() {
			filled, err := s.fill(ctx, kind)

			mu.Lock()
			defer mu.Unlock()

			total += filled
			if err != nil {
				errs = append(errs, fmt.Errorf("fill in %s: %w", kind, err))
			}
		})
	}
	wg.Wait()

	counts, err := s.repo.CountTitles(ctx)
	if err != nil {
		errs = append(errs, err)
	} else {
		recordCounts(counts)
	}

	return total, errors.Join(errs...)
}

func (s *service) fill(ctx context.Context, kind model.ExternalKind) (int, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "fill in outside titles", trace.WithAttributes(attribute.String("kind", string(kind))))
	defer span.End()

	filled, err := s.fillKind(ctx, kind)
	span.SetAttributes(attribute.Int("filled", filled))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		logger.Ctx(ctx).Error().Err(err).Str("kind", string(kind)).Msg("could not fill in outside titles")

		return 0, err
	}

	if filled > 0 {
		logger.Ctx(ctx).Info().Str("kind", string(kind)).Int("count", filled).Msg("filled in outside titles")
	}

	return filled, nil
}

func (s *service) fillKind(ctx context.Context, kind model.ExternalKind) (int, error) {
	waiting, err := s.repo.AnyQueued(ctx, kind.MediaType())
	if err != nil {
		return 0, err
	}
	if waiting {
		fillSkipped.WithLabelValues(string(kind)).Inc()
		logger.Ctx(ctx).Debug().Str("kind", string(kind)).Msg("left the source to writers waiting on titles")

		return 0, nil
	}

	unfetched, err := s.repo.ListUnfetched(ctx, kind, batchSize)
	if err != nil {
		return 0, err
	}

	if err := s.listed.FetchTitles(ctx, unfetched); err != nil {
		return 0, err
	}

	return len(unfetched), nil
}
