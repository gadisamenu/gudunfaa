-- name: InsertMedia :exec
INSERT INTO media_files (id, uploaded_by, status, original_key, original_type, original_bytes, title,
                         speaker_name, speaker_mode, region_id, consent_method, consent_date)
VALUES ($1, $2, 'processing', $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: GetMedia :one
SELECT * FROM media_files WHERE id = $1;

-- name: GetMediaForUpdate :one
SELECT * FROM media_files WHERE id = $1 FOR UPDATE;

-- name: MarkMediaReady :exec
UPDATE media_files SET status = 'ready', key = $2, bytes = $3, duration_ms = $4, error = NULL WHERE id = $1;

-- name: MarkMediaFailed :exec
UPDATE media_files SET status = 'failed', error = $2 WHERE id = $1;

-- name: AttachMedia :exec
UPDATE media_files SET item_type = $2, item_id = $3, attached_at = now() WHERE id = $1;

-- name: ListItemMedia :many
SELECT * FROM media_files
WHERE item_type = $1 AND item_id = $2 AND status = 'ready'
ORDER BY attached_at, id;

-- name: CountItemMedia :one
SELECT count(*)::int FROM media_files WHERE item_type = $1 AND item_id = $2;

-- name: DeleteItemMedia :many
DELETE FROM media_files WHERE item_type = $1 AND item_id = $2 RETURNING id, original_key, key;

-- name: ListStaleUploads :many
-- Uploads never attached to an approved contribution, oldest first.
SELECT id, original_key, key FROM media_files
WHERE item_id IS NULL AND created_at < @before::timestamptz
ORDER BY created_at
LIMIT 200;

-- name: DeleteUnattachedMedia :execrows
DELETE FROM media_files WHERE id = $1 AND item_id IS NULL;

-- name: ListAllMediaKeys :many
SELECT id, item_type, item_id, original_key, key FROM media_files WHERE item_id IS NOT NULL ORDER BY id;

-- name: ListItemMediaForExport :many
SELECT * FROM media_files WHERE item_type = $1 AND item_id = $2 AND status = 'ready' ORDER BY attached_at, id;

-- name: ImportMedia :exec
INSERT INTO media_files (id, item_type, item_id, uploaded_by, status, original_key, original_type, original_bytes, key, bytes,
                         duration_ms, error, title, speaker_name, speaker_mode, region_id, consent_method, consent_date, created_at, attached_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20);
