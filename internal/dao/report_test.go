package dao_test

import (
	"context"
	"testing"
	"time"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReportDAO_OneOpenReportPerReaderAndThing(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, repos)
	writer := daotest.CreateUser(t, repos)
	story := uuid.NewString()
	report := spec.NewReport{ReporterID: reader.ID, TargetType: "fanfic", TargetID: story, SubjectID: &writer.ID, Excerpt: "Lamps", Reason: "copied"}

	// when
	first, firstErr := repos.Report.Create(ctx, report)
	again, againErr := repos.Report.Create(ctx, report)
	listed, total, listErr := repos.Report.List(ctx, spec.ReportFilter{Status: "open", Limit: 10})

	// then
	require.NoError(t, firstErr)
	require.NoError(t, againErr)
	require.NoError(t, listErr)
	assert.True(t, first)
	assert.False(t, again)
	assert.Equal(t, 1, total)
	require.Len(t, listed, 1)
	require.NotNil(t, listed[0].Subject)
	assert.Equal(t, writer.Username, listed[0].Subject.Username)
	assert.Equal(t, reader.Username, listed[0].Reporter.Username)
	assert.Equal(t, "Lamps", listed[0].Excerpt)
}

func TestReportDAO_DeleteResolvedBefore_KeepsOpenAndRecentReports(t *testing.T) {
	// given an old resolved report, a recent resolved one and an old open one
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, repos)
	moderator := daotest.CreateUser(t, repos)
	for _, target := range []string{"old", "recent", "waiting"} {
		_, err := repos.Report.Create(ctx, spec.NewReport{ReporterID: reader.ID, TargetType: "user", TargetID: target, Reason: "spam"})
		require.NoError(t, err)
	}
	_, err := repos.DB().ExecContext(ctx, "UPDATE reports SET status = 'resolved', resolved_by = $1, resolved_at = NOW() - INTERVAL '401 days' WHERE target_id = 'old'", moderator.ID)
	require.NoError(t, err)
	_, err = repos.DB().ExecContext(ctx, "UPDATE reports SET status = 'resolved', resolved_by = $1, resolved_at = NOW() WHERE target_id = 'recent'", moderator.ID)
	require.NoError(t, err)
	_, err = repos.DB().ExecContext(ctx, "UPDATE reports SET created_at = NOW() - INTERVAL '500 days' WHERE target_id = 'waiting'")
	require.NoError(t, err)

	// when
	deleted, err := repos.Report.DeleteResolvedBefore(ctx, time.Now().Add(-400*24*time.Hour))

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, deleted)
	_, total, listErr := repos.Report.List(ctx, spec.ReportFilter{Limit: 10})
	require.NoError(t, listErr)
	assert.Equal(t, 2, total)
}

func TestReportDAO_ResolvesOnceAndThenTakesANewReport(t *testing.T) {
	// given
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	reader := daotest.CreateUser(t, repos)
	moderator := daotest.CreateUser(t, repos)
	report := spec.NewReport{ReporterID: reader.ID, TargetType: "user", TargetID: uuid.NewString(), Reason: "spam"}
	_, err := repos.Report.Create(ctx, report)
	require.NoError(t, err)
	listed, _, err := repos.Report.List(ctx, spec.ReportFilter{Limit: 10})
	require.NoError(t, err)
	id := listed[0].ID

	// when
	resolved, resolveErr := repos.Report.Resolve(ctx, spec.ReportResolution{ID: id, ResolvedBy: moderator.ID, Comment: "Warned them."})
	twice, twiceErr := repos.Report.Resolve(ctx, spec.ReportResolution{ID: id, ResolvedBy: moderator.ID})
	reopened, reopenErr := repos.Report.Create(ctx, report)
	closed, closedTotal, closedErr := repos.Report.List(ctx, spec.ReportFilter{Status: "resolved", Limit: 10})
	ref, refErr := repos.Report.GetByID(ctx, id)
	missing, missingErr := repos.Report.GetByID(ctx, id+1000)

	// then
	require.NoError(t, resolveErr)
	require.NoError(t, twiceErr)
	require.NoError(t, reopenErr)
	require.NoError(t, closedErr)
	require.NoError(t, refErr)
	require.NoError(t, missingErr)
	assert.True(t, resolved)
	assert.False(t, twice)
	assert.True(t, reopened, "a resolved report does not stop a new one")
	assert.Equal(t, 1, closedTotal)
	assert.Equal(t, "Warned them.", closed[0].ResolutionComment)
	assert.NotEmpty(t, closed[0].ResolvedAt)
	assert.Equal(t, "resolved", ref.Status)
	assert.Nil(t, missing)
}
