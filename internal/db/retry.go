package db

import (
	"context"
	"database/sql/driver"
	"errors"
	"strconv"
	"sync/atomic"
	"time"

	"fanfiction.moe/internal/config"

	"github.com/jackc/pgx/v5/pgconn"
)

type (
	retryingConnector struct {
		driver.Connector
	}

	RetrySettingsListener struct{}
)

var (
	retryWait atomic.Int64
)

func SetRetryInterval(wait time.Duration) {
	if wait > 0 {
		retryWait.Store(int64(wait))
	}
}

func (RetrySettingsListener) OnSettingChanged(key config.SiteSettingKey, value string) {
	if key != config.SettingRetryIntervalSecs.Key {
		return
	}

	seconds, err := strconv.Atoi(value)
	if err != nil {
		return
	}

	SetRetryInterval(time.Duration(seconds) * time.Second)
}

func (c retryingConnector) Connect(ctx context.Context) (driver.Conn, error) {
	for {
		conn, err := c.Connector.Connect(ctx)
		wait := time.Duration(retryWait.Load())
		if err == nil || wait <= 0 || !unreachable(err) {
			return conn, err
		}

		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(wait):
		}
	}
}

func unreachable(err error) bool {
	var connectErr *pgconn.ConnectError
	var refused *pgconn.PgError

	return errors.As(err, &connectErr) && !errors.As(err, &refused)
}
