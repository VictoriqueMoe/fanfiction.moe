package repository

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	BlockRepository interface {
		dao.BlockDAO
	}

	blockRepository struct {
		dao.BlockDAO

		db            *sql.DB
		subscriptions SubscriptionRepository
		cache         *cache.Manager
	}
)

func NewBlockRepo(handle *sql.DB, d dao.BlockDAO, subscriptions SubscriptionRepository, c *cache.Manager) BlockRepository {
	return &blockRepository{BlockDAO: d, db: handle, subscriptions: subscriptions, cache: c}
}

func (r *blockRepository) GetBlockedIDs(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	load := func(ctx context.Context) ([]uuid.UUID, error) {
		return r.BlockDAO.GetBlockedIDs(ctx, userID, tx...)
	}

	return r.cache.Load(ctx, cache.UserBlockedIDs.Key(userID.String()), load)
}

func (r *blockRepository) Block(ctx context.Context, s spec.BlockSpec, tx ...*sql.Tx) error {
	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		if err := r.BlockDAO.Block(ctx, s, tx); err != nil {
			return err
		}

		return r.subscriptions.DeleteBetween(ctx, spec.BlockPairSpec{UserA: s.BlockerID, UserB: s.BlockedID}, tx)
	})
	if err != nil {
		return err
	}

	r.invalidateBlockedIDs(ctx, s)

	return nil
}

func (r *blockRepository) Unblock(ctx context.Context, s spec.BlockSpec, tx ...*sql.Tx) error {
	if err := r.BlockDAO.Unblock(ctx, s, tx...); err != nil {
		return err
	}

	r.invalidateBlockedIDs(ctx, s)

	return nil
}

func (r *blockRepository) invalidateBlockedIDs(ctx context.Context, s spec.BlockSpec) {
	keys := []cache.Key{
		cache.UserBlockedIDs.Key(s.BlockerID.String()),
		cache.UserBlockedIDs.Key(s.BlockedID.String()),
	}

	if err := r.cache.Del(ctx, keys...); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("blocker_id", s.BlockerID.String()).Str("blocked_id", s.BlockedID.String()).Msg("failed to invalidate blocked id cache after write")
	}
}
