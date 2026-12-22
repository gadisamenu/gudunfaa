-- name: InsertEvent :exec
INSERT INTO events_log (id, type, item_type, item_id, data, occurred_at)
VALUES ($1, $2, $3, $4, $5, $6);
