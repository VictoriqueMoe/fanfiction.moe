package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (w storyWorld) rowCountsAgreeWithARecount(t *testing.T) {
	t.Helper()

	var wrong int
	err := w.repos.DB().QueryRowContext(context.Background(), `
		WITH recount AS (
		    SELECT 'users:' AS name, COUNT(*) AS total FROM users
		    UNION ALL SELECT 'suggestions:', COUNT(*) FROM suggestions
		    UNION ALL SELECT 'suggestions:' || status, COUNT(*) FROM suggestions GROUP BY status
		    UNION ALL SELECT 'reports:', COUNT(*) FROM reports
		    UNION ALL SELECT 'reports:' || status, COUNT(*) FROM reports GROUP BY status
		    UNION ALL SELECT 'audit_log:', COUNT(*) FROM audit_log
		    UNION ALL SELECT 'audit_log:' || action, COUNT(*) FROM audit_log GROUP BY action
		    UNION ALL SELECT 'universes:' || CASE WHEN deleted_at IS NULL THEN 'live' ELSE 'deleted' END, COUNT(*)
		              FROM universes GROUP BY 1
		)
		SELECT COUNT(*) FROM recount r
		FULL JOIN row_counts c USING (name)
		WHERE COALESCE(r.total, 0) <> COALESCE(c.total, 0)`).Scan(&wrong)
	require.NoError(t, err)
	assert.Zero(t, wrong, "stored list totals differ from a recount")
}

func TestRowCounts_FollowEveryChangeToTheCountedLists(t *testing.T) {
	// given a reader with a suggestion, a report and an audit entry
	w := newStoryWorld(t)
	reader := daotest.CreateUser(t, w.repos)
	w.exec(t, `INSERT INTO suggestions (author_id, body) VALUES ($1, 'More tags')`, reader.ID)
	w.exec(t, `INSERT INTO reports (reporter_id, target_type, target_id, reason) VALUES ($1, 'user', $2, 'spam')`, reader.ID, w.author.String())
	w.exec(t, `INSERT INTO audit_log (actor_id, action, target_type, target_id) VALUES ($1, 'user.ban', 'user', $2)`, w.author, reader.ID.String())
	w.rowCountsAgreeWithARecount(t)

	// when the suggestion is done, the report resolved, and the reader's account deleted
	w.exec(t, `UPDATE suggestions SET status = 'done' WHERE author_id = $1`, reader.ID)
	w.exec(t, `UPDATE reports SET status = 'resolved', resolved_at = NOW() WHERE reporter_id = $1`, reader.ID)
	w.rowCountsAgreeWithARecount(t)
	w.exec(t, `DELETE FROM users WHERE id = $1`, reader.ID)

	// then
	w.rowCountsAgreeWithARecount(t)
}
