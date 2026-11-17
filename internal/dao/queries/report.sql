-- name: CreateReport :execrows
INSERT INTO reports (reporter_id, target_type, target_id, context_id, subject_id, excerpt, reason)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (reporter_id, target_type, target_id) WHERE status = 'open' DO NOTHING;

-- name: ListReports :many
SELECT r.id, r.reporter_id, u.username AS reporter_username, u.display_name AS reporter_display_name,
       r.target_type, r.target_id, r.context_id, r.subject_id,
       COALESCE(s.username, '')::text AS subject_username, COALESCE(s.display_name, '')::text AS subject_display_name,
       r.excerpt, r.reason, r.status, r.resolved_by, COALESCE(ru.display_name, ru.username, '')::text AS resolved_by_name,
       COALESCE(ru.username, '')::text AS resolved_by_username,
       r.resolution_comment, r.resolved_at, r.created_at
FROM reports r
JOIN users u ON u.id = r.reporter_id
LEFT JOIN users s ON s.id = r.subject_id
LEFT JOIN users ru ON ru.id = r.resolved_by
WHERE (sqlc.narg(status)::text IS NULL OR r.status = sqlc.narg(status)::text)
ORDER BY r.created_at DESC, r.id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountReports :one
SELECT COALESCE((SELECT total FROM row_counts WHERE name = 'reports:' || COALESCE(sqlc.narg(status)::text, '')), 0)::bigint;

-- name: GetReportByID :one
SELECT id, reporter_id, target_type, target_id, status FROM reports WHERE id = $1;

-- name: DeleteResolvedReportsBefore :execrows
DELETE FROM reports WHERE status = 'resolved' AND resolved_at < sqlc.arg(cutoff)::timestamptz;

-- name: ResolveReport :execrows
UPDATE reports SET status = 'resolved', resolved_by = $1, resolution_comment = $2, resolved_at = NOW()
WHERE id = $3 AND status = 'open';
