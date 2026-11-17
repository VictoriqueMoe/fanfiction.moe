package db

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"fanfiction.moe/internal/config"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	scriptedConnector struct {
		attempts []error
		calls    int
	}

	openConn struct {
		driver.Conn
	}
)

func (c *scriptedConnector) Connect(context.Context) (driver.Conn, error) {
	err := c.attempts[c.calls]
	c.calls++
	if err != nil {
		return nil, err
	}

	return openConn{}, nil
}

func (c *scriptedConnector) Driver() driver.Driver {
	return nil
}

func unreachableDatabase() error {
	return &pgconn.ConnectError{Config: &pgconn.Config{}}
}

func TestRetryingConnector_WaitsAndTriesAgainWhileTheDatabaseCannotBeReached(t *testing.T) {
	// given a database that is down for two attempts
	SetRetryInterval(time.Millisecond)
	inner := &scriptedConnector{attempts: []error{unreachableDatabase(), unreachableDatabase(), nil}}

	// when
	conn, err := retryingConnector{Connector: inner}.Connect(context.Background())

	// then
	require.NoError(t, err)
	assert.NotNil(t, conn)
	assert.Equal(t, 3, inner.calls)
}

func TestRetryingConnector_GivesBackAnyOtherErrorAtOnce(t *testing.T) {
	// given the database answers and refuses, which waiting will not fix
	SetRetryInterval(time.Millisecond)
	refused := &pgconn.PgError{Code: "28P01"}
	inner := &scriptedConnector{attempts: []error{refused}}

	// when
	_, err := retryingConnector{Connector: inner}.Connect(context.Background())

	// then
	require.ErrorIs(t, err, refused)
	assert.Equal(t, 1, inner.calls)
}

func TestRetryingConnector_StopsWaitingWhenTheCallerGivesUp(t *testing.T) {
	// given a database that stays down and a caller that has already gone
	SetRetryInterval(time.Hour)
	inner := &scriptedConnector{attempts: []error{unreachableDatabase()}}
	ctx, stop := context.WithCancel(context.Background())
	stop()

	// when
	_, err := retryingConnector{Connector: inner}.Connect(ctx)

	// then
	var connectErr *pgconn.ConnectError
	require.True(t, errors.As(err, &connectErr))
	assert.Equal(t, 1, inner.calls)
}

func TestRetrySettingsListener_UsesTheNewIntervalInSeconds(t *testing.T) {
	// when
	RetrySettingsListener{}.OnSettingChanged(config.SettingRetryIntervalSecs.Key, "45")

	// then
	assert.Equal(t, 45*time.Second, time.Duration(retryWait.Load()))
}
