-- name: ListPaths :many
SELECT p.*, (SELECT count(*) FROM learn_steps s WHERE s.path_id = p.id)::int AS steps
FROM learn_paths p
WHERE sqlc.arg(all_paths)::bool OR p.status = 'published'
ORDER BY p.position, p.title;

-- name: GetPathBySlug :one
SELECT * FROM learn_paths WHERE slug = $1;

-- name: GetPathForUpdate :one
SELECT * FROM learn_paths WHERE id = $1 FOR UPDATE;

-- name: InsertPath :one
INSERT INTO learn_paths (id, slug, title, summary, level, status, position, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdatePath :one
UPDATE learn_paths
SET slug = $2, title = $3, summary = $4, level = $5, status = $6, position = $7, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeletePath :exec
DELETE FROM learn_paths WHERE id = $1;

-- name: ListSteps :many
SELECT * FROM learn_steps WHERE path_id = $1 ORDER BY position;

-- name: ListStepKeys :many
SELECT id, item_type, item_id FROM learn_steps WHERE path_id = $1;

-- name: DeleteStep :exec
DELETE FROM learn_steps WHERE id = $1;

-- name: ShiftSteps :exec
UPDATE learn_steps SET position = position + 100000 WHERE path_id = $1;

-- name: UpsertStep :exec
INSERT INTO learn_steps (id, path_id, position, item_type, item_id, note)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (path_id, item_type, item_id) DO UPDATE SET position = EXCLUDED.position, note = EXCLUDED.note;

-- name: DeleteStepsForItem :execrows
DELETE FROM learn_steps WHERE item_type = $1 AND item_id = $2;

-- name: ListDone :many
SELECT p.step_id FROM learn_progress p JOIN learn_steps s ON s.id = p.step_id
WHERE p.user_id = $1 AND s.path_id = ANY(@path_ids::uuid[]);

-- name: MarkDone :exec
INSERT INTO learn_progress (user_id, step_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: UnmarkDone :exec
DELETE FROM learn_progress WHERE user_id = $1 AND step_id = $2;

-- name: GetStep :one
SELECT * FROM learn_steps WHERE id = $1;
