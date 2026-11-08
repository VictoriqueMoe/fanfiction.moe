package repository

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/logger"
)

func invalidateAfterCommit(ctx context.Context, c *cache.Manager, tx []*sql.Tx, keys []cache.Key) {
	db.AfterCommit(tx, func() {
		if err := c.Del(context.WithoutCancel(ctx), keys...); err != nil {
			logger.Ctx(ctx).Error().Err(err).Msg("failed to invalidate cache after write")
		}
	})
}
