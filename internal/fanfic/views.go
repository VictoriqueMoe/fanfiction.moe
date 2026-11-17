package fanfic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

func (s *service) recordView(ctx context.Context, id uuid.UUID, identity string) bool {
	viewerHash, err := s.viewHasher.Hash(ctx, identity)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("fanfic_id", id.String()).Msg("view not counted, no view hash key")

		return false
	}

	isNew, err := s.fanficRepo.RecordView(ctx, spec.ViewRecord{TargetID: id, ViewerHash: viewerHash})
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("fanfic_id", id.String()).Msg("record fanfic view failed")

		return false
	}

	return isNew
}

func (s *service) PruneViews(ctx context.Context) (int64, error) {
	return s.fanficRepo.DeleteViewsBefore(ctx, s.now().Add(-48*time.Hour))
}

func (s *service) CountViews(ctx context.Context) {
	for ctx.Err() == nil {
		n, err := s.countQueuedViews(ctx)
		if err != nil {
			logger.Ctx(ctx).Error().Err(err).Msg("count queued story hits failed")
		}
		if err == nil && n > 0 {
			continue
		}
	}
}

func (s *service) countQueuedViews(ctx context.Context) (int, error) {
	queued, popErr := s.cache.PopAll(ctx, cache.ViewQueue.Key())
	if len(queued) == 0 {
		return 0, popErr
	}

	errs := []error{popErr}
	views := map[uuid.UUID]int32{}
	for _, raw := range queued {
		id, err := uuid.Parse(raw)
		if err != nil {
			errs = append(errs, fmt.Errorf("queued view %q: %w", raw, err))
			continue
		}
		views[id]++
	}

	counts := spec.ViewCounts{}
	for id, count := range views {
		counts.FanficIDs = append(counts.FanficIDs, id)
		counts.Views = append(counts.Views, count)
	}

	if err := s.fanficRepo.SaveViewCounts(ctx, counts); err != nil {
		if requeueErr := s.cache.Push(ctx, cache.ViewQueue.Key(), queued...); requeueErr != nil {
			return 0, errors.Join(err, fmt.Errorf("put %d views back on the queue: %w", len(queued), requeueErr))
		}

		return 0, err
	}

	return len(queued), errors.Join(errs...)
}
