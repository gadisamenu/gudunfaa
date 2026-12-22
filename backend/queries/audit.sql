-- name: InsertAudit :exec
INSERT INTO audit_log (id, actor_id, actor_name, action, item_type, item_id, detail)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListAudit :many
SELECT id, actor_id, actor_name, action, item_type, item_id, detail, created_at
FROM audit_log
WHERE (sqlc.narg('action')::text IS NULL OR action LIKE sqlc.narg('action')::text || '%')
  AND (created_at, id) < (@before_at::timestamptz, @before_id::uuid)
ORDER BY created_at DESC, id DESC
LIMIT @lim;
