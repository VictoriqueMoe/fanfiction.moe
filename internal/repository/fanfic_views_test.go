package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/cache/engines"
	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	valkeymock "github.com/valkey-io/valkey-go/mock"
	"go.uber.org/mock/gomock"
)

func queuedViewRepo(t *testing.T) (*fanficRepository, *dao.MockFanficDAO, *valkeymock.Client) {
	t.Helper()

	client := valkeymock.NewClient(gomock.NewController(t))
	fanfics := dao.NewMockFanficDAO(t)

	return &fanficRepository{FanficDAO: fanfics, cache: cache.NewManager(engines.NewValkeyWithClient(client))}, fanfics, client
}

func TestRecordView_QueuesANewHitInsteadOfSavingIt(t *testing.T) {
	// given
	repo, fanfics, client := queuedViewRepo(t)
	view := spec.ViewRecord{TargetID: uuid.New(), ViewerHash: "reader"}
	tx := &sql.Tx{}
	fanfics.EXPECT().RecordView(mock.Anything, view, []*sql.Tx{tx}).Return(true, nil)
	client.EXPECT().Do(gomock.Any(), valkeymock.Match("RPUSH", "views:queue", view.TargetID.String())).Return(valkeymock.Result(valkeymock.ValkeyInt64(1)))

	// when
	counted, err := repo.RecordView(context.Background(), view, tx)

	// then IncrementViewCount is never expected, so the mock fails the test if the hit is saved straight away
	require.NoError(t, err)
	assert.True(t, counted)
}

func TestRecordView_QueuesInMemoryWhenValkeyIsOff(t *testing.T) {
	// given no Valkey
	fanfics := dao.NewMockFanficDAO(t)
	memory := engines.NewInMemory(1 << 20)
	repo := &fanficRepository{FanficDAO: fanfics, cache: cache.NewManager(memory)}
	view := spec.ViewRecord{TargetID: uuid.New(), ViewerHash: "reader"}
	tx := &sql.Tx{}
	fanfics.EXPECT().RecordView(mock.Anything, view, []*sql.Tx{tx}).Return(true, nil)

	// when
	counted, err := repo.RecordView(context.Background(), view, tx)

	// then
	require.NoError(t, err)
	assert.True(t, counted)
	queued, err := memory.PopAll(context.Background(), "views:queue")
	require.NoError(t, err)
	assert.Equal(t, []string{view.TargetID.String()}, queued)
}

func TestRecordView_SavesTheHitStraightAwayWhenTheQueueFails(t *testing.T) {
	// given Valkey refuses the push
	repo, fanfics, client := queuedViewRepo(t)
	view := spec.ViewRecord{TargetID: uuid.New(), ViewerHash: "reader"}
	tx := &sql.Tx{}
	fanfics.EXPECT().RecordView(mock.Anything, view, []*sql.Tx{tx}).Return(true, nil)
	client.EXPECT().Do(gomock.Any(), valkeymock.Match("RPUSH", "views:queue", view.TargetID.String())).Return(valkeymock.ErrorResult(errors.New("connection reset")))
	fanfics.EXPECT().IncrementViewCount(mock.Anything, view.TargetID, []*sql.Tx{tx}).Return(nil)

	// when the dedupe row and the count are saved together
	counted, err := repo.RecordView(context.Background(), view, tx)

	// then
	require.NoError(t, err)
	assert.True(t, counted)
}

func TestRecordView_CountsNothingForARepeatView(t *testing.T) {
	// given
	repo, fanfics, _ := queuedViewRepo(t)
	view := spec.ViewRecord{TargetID: uuid.New(), ViewerHash: "reader"}
	tx := &sql.Tx{}
	fanfics.EXPECT().RecordView(mock.Anything, view, []*sql.Tx{tx}).Return(false, nil)

	// when
	counted, err := repo.RecordView(context.Background(), view, tx)

	// then
	require.NoError(t, err)
	assert.False(t, counted)
}

func TestSaveViewCounts_WritesTheCountsInsideOneTransaction(t *testing.T) {
	// given
	repo, fanfics, _ := queuedViewRepo(t)
	counts := spec.ViewCounts{FanficIDs: []uuid.UUID{uuid.New()}, Views: []int32{3}}
	tx := &sql.Tx{}
	fanfics.EXPECT().AddViewCounts(mock.Anything, counts, []*sql.Tx{tx}).Return(nil)

	// when
	err := repo.SaveViewCounts(context.Background(), counts, tx)

	// then
	require.NoError(t, err)
}
