-- name: CreateUser :one
INSERT INTO identity_users (id, email, display_name, password_hash, role)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, email, display_name, role, status, created_at;

-- name: GetUserByEmail :one
SELECT id, email, display_name, password_hash, role, status, created_at
FROM identity_users
WHERE email = $1;

-- name: SetUserRole :execrows
UPDATE identity_users SET role = $2, updated_at = now() WHERE email = $1;

-- name: CreateSession :exec
INSERT INTO identity_sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: GetSessionUser :one
SELECT u.id, u.email, u.display_name, u.role, u.status, u.created_at
FROM identity_sessions s
JOIN identity_users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now() AND u.status = 'active';

-- name: DeleteSession :exec
DELETE FROM identity_sessions WHERE token_hash = $1;

-- name: DeleteExpiredSessions :execrows
DELETE FROM identity_sessions WHERE expires_at <= now();

-- name: GetUserByID :one
SELECT id, email, display_name, role, status, created_at FROM identity_users WHERE id = $1;

-- name: GetUserByIDForUpdate :one
SELECT id, email, display_name, role, status, created_at FROM identity_users WHERE id = $1 FOR UPDATE;

-- name: SetUserStatus :exec
UPDATE identity_users SET status = $2, updated_at = now() WHERE id = $1;

-- name: SetUserRoleByID :exec
UPDATE identity_users SET role = $2, updated_at = now() WHERE id = $1;

-- name: DeleteUserSessions :exec
DELETE FROM identity_sessions WHERE user_id = $1;

-- name: ListUsers :many
SELECT id, email, display_name, role, status, created_at
FROM identity_users
WHERE (sqlc.narg('q')::text IS NULL OR email ILIKE '%' || sqlc.narg('q')::text || '%' OR display_name ILIKE '%' || sqlc.narg('q')::text || '%')
  AND (created_at, id) < (@before_at::timestamptz, @before_id::uuid)
ORDER BY created_at DESC, id DESC
LIMIT @lim;
