-- name: InsertRevision :exec
INSERT INTO archive_revisions (id, item_type, item_id, version, data, changed_by, note)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListRevisions :many
SELECT id, version, data, changed_by, note, created_at
FROM archive_revisions
WHERE item_type = $1 AND item_id = $2
ORDER BY version DESC
LIMIT 50;

-- name: DeleteRevisionsForItem :exec
-- Only used by the D8 purge; history is otherwise append-only.
DELETE FROM archive_revisions WHERE item_type = $1 AND item_id = $2;

-- name: ImportRevision :exec
INSERT INTO archive_revisions (id, item_type, item_id, version, data, changed_by, note, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListAllRevisions :many
SELECT * FROM archive_revisions WHERE item_type = $1 AND item_id = $2 ORDER BY version;
