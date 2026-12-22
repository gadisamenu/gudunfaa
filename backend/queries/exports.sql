-- name: InsertRun :exec
INSERT INTO exports_runs (id, kind, scope, status, requested_by) VALUES ($1, $2, $3, 'running', $4);

-- name: GetRun :one
SELECT * FROM exports_runs WHERE id = $1;

-- name: FinishRun :exec
UPDATE exports_runs SET status = 'done', key = $2, bytes = $3, counts = $4, verified = $5, finished_at = now(), error = NULL WHERE id = $1;

-- name: FailRun :exec
UPDATE exports_runs SET status = 'failed', error = $2, finished_at = now() WHERE id = $1;

-- name: ListRuns :many
SELECT * FROM exports_runs WHERE kind = $1 ORDER BY created_at DESC LIMIT 30;

-- name: LatestDone :one
SELECT * FROM exports_runs
WHERE kind = @kind AND status = 'done' AND (sqlc.narg('scope')::text IS NULL OR scope = sqlc.narg('scope')::text)
ORDER BY created_at DESC
LIMIT 1;

-- name: OldBackups :many
-- Backups beyond the newest @keep, to delete.
SELECT id, key FROM exports_runs
WHERE kind = 'backup' AND status = 'done'
ORDER BY created_at DESC
OFFSET @keep;

-- name: DeleteRun :exec
DELETE FROM exports_runs WHERE id = $1;

-- name: ListDoneExports :many
SELECT id, key FROM exports_runs WHERE kind = 'export' AND status = 'done' AND scope = $1;

-- name: WithdrawRun :exec
UPDATE exports_runs SET status = 'withdrawn', error = $2 WHERE id = $1;

-- name: CountRunning :one
SELECT count(*)::int FROM exports_runs WHERE kind = 'export' AND status = 'running' AND scope = $1;
