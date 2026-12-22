-- name: InsertSubmission :exec
INSERT INTO contributions_submissions (
    id, kind, target_id, base_version, payload, title, status, sharing,
    attribution_mode, attribution_name, licence, holder, note, duplicate_of, submitted_by, submitter_name, media
) VALUES (
    $1, $2, $3, $4, $5, $6, 'pending', $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
);

-- name: GetSubmission :one
SELECT * FROM contributions_submissions WHERE id = $1;

-- name: GetSubmissionForUpdate :one
SELECT * FROM contributions_submissions WHERE id = $1 FOR UPDATE;

-- name: UpdateSubmissionContent :exec
UPDATE contributions_submissions
SET payload = $2, title = $3, sharing = $4, attribution_mode = $5, attribution_name = $6,
    licence = $7, holder = $8, note = $9, duplicate_of = $10, media = $11,
    status = 'pending', updated_at = now()
WHERE id = $1;

-- name: SetSubmissionStatus :exec
UPDATE contributions_submissions
SET status = $2, reviewed_by = $3, review_note = $4, result_id = $5,
    reviewed_at = CASE WHEN $3::uuid IS NULL THEN reviewed_at ELSE now() END,
    updated_at = now()
WHERE id = $1;

-- name: ListMySubmissions :many
SELECT * FROM contributions_submissions
WHERE submitted_by = $1
ORDER BY created_at DESC
LIMIT 100;

-- name: ListQueue :many
SELECT * FROM contributions_submissions
WHERE status = @status AND (created_at, id) > (@after_at::timestamptz, @after_id::uuid)
ORDER BY created_at, id
LIMIT @lim;

-- name: ScrubSubmissionsForItem :execrows
-- Called after a purge (D8): keep the record that a submission existed, drop its content.
UPDATE contributions_submissions
SET payload = '{}', title = '', holder = NULL, note = NULL, attribution_name = NULL, updated_at = now()
WHERE target_id = $1 OR result_id = $1;

-- name: CountSubmissionsByStatus :many
SELECT status, count(*)::int AS n FROM contributions_submissions GROUP BY status;

-- name: MediaInReview :many
-- Uploads named by contributions still waiting for a decision.
SELECT DISTINCT m::uuid AS id
FROM contributions_submissions s, unnest(s.media) AS m
WHERE s.status IN ('pending', 'changes_requested') AND s.media && @ids::uuid[];
