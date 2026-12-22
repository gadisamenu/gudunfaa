-- name: InsertCredit :exec
INSERT INTO consent_credits (id, item_type, item_id, contributor_id, display_name, has_holder, holder_name, holder, licence, submission_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: ListCredits :many
SELECT contributor_id, display_name, has_holder, holder_name, licence
FROM consent_credits
WHERE item_type = $1 AND item_id = $2
ORDER BY created_at;

-- name: IsCredited :one
SELECT EXISTS (
    SELECT 1 FROM consent_credits WHERE item_type = $1 AND item_id = $2 AND contributor_id = $3
);

-- name: FirstContributor :one
SELECT contributor_id FROM consent_credits
WHERE item_type = $1 AND item_id = $2
ORDER BY created_at
LIMIT 1;

-- name: DeleteCreditsForItem :exec
DELETE FROM consent_credits WHERE item_type = $1 AND item_id = $2;

-- name: InsertRemoval :one
INSERT INTO consent_removals (
    id, item_type, item_id, requested_by, relation, reason, details,
    status, item_hidden, decided_by, decision_note, decided_at, hidden_at, purge_after
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: GetRemovalForUpdate :one
SELECT * FROM consent_removals WHERE id = $1 FOR UPDATE;

-- name: UpdateRemoval :one
UPDATE consent_removals
SET status = $2, item_hidden = $3, decided_by = $4, decision_note = $5,
    decided_at = now(), hidden_at = $6, purge_after = $7
WHERE id = $1
RETURNING *;

-- name: CountOtherHidingRemovals :one
-- Another active request still keeps the item hidden.
SELECT count(*) FROM consent_removals
WHERE item_type = $1 AND item_id = $2 AND id <> $3 AND item_hidden AND status IN ('open', 'hidden');

-- name: ListRemovals :many
SELECT * FROM consent_removals
WHERE status = @status AND (created_at, id) > (@after_at::timestamptz, @after_id::uuid)
ORDER BY created_at, id
LIMIT @lim;

-- name: DuePurges :many
SELECT * FROM consent_removals
WHERE status = 'hidden' AND purge_after <= now()
ORDER BY purge_after
LIMIT 100
FOR UPDATE SKIP LOCKED;

-- name: MarkItemRemovalsPurged :exec
UPDATE consent_removals
SET status = 'purged', details = NULL, decided_at = now()
WHERE item_type = $1 AND item_id = $2 AND status IN ('open', 'hidden');

-- name: InsertSharingLog :exec
INSERT INTO consent_sharing_log (id, item_type, item_id, from_sharing, to_sharing, changed_by, actor_role)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: CountRemovalsByStatus :many
SELECT status, count(*)::int AS n FROM consent_removals GROUP BY status;

-- name: ListCreditsForExport :many
SELECT * FROM consent_credits WHERE item_type = $1 AND item_id = $2 ORDER BY created_at;

-- name: ImportCredit :exec
INSERT INTO consent_credits (id, item_type, item_id, contributor_id, display_name, has_holder, holder_name, holder, licence, submission_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: ListActiveRemovalsForExport :many
-- Requests still open or waiting to purge must move with the item, so the
-- purge still happens on the new site (D8).
SELECT * FROM consent_removals WHERE item_type = $1 AND item_id = $2 AND status IN ('open', 'hidden') ORDER BY created_at;

-- name: ImportRemoval :exec
INSERT INTO consent_removals (id, item_type, item_id, requested_by, relation, reason, details, status, item_hidden,
                              decided_by, decision_note, created_at, decided_at, hidden_at, purge_after)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15);
