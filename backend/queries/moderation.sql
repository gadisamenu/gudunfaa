-- name: InsertReport :one
INSERT INTO moderation_reports (id, item_type, item_id, reported_user_id, reason, details, reported_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetReportForUpdate :one
SELECT * FROM moderation_reports WHERE id = $1 FOR UPDATE;

-- name: ListReports :many
SELECT * FROM moderation_reports
WHERE status = @status AND (created_at, id) > (@after_at::timestamptz, @after_id::uuid)
ORDER BY created_at, id
LIMIT @lim;

-- name: CountOpenReports :one
SELECT count(*)::int FROM moderation_reports WHERE status = 'open';

-- name: HandleReport :exec
UPDATE moderation_reports
SET status = $2, resolution_note = $3, handled_by = $4, handled_at = now()
WHERE id = $1;

-- name: ScrubReportsForItem :execrows
-- After a purge (D8) reports keep only that they happened.
UPDATE moderation_reports SET details = NULL WHERE item_id = $1;
