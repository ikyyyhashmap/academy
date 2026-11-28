-- name: CreateUser :one
INSERT INTO users (id, handle, email, display_name, role, password_hash)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, handle, email, display_name, role, created_at;

-- name: GetUserByHandleOrEmail :one
SELECT id, handle, email, display_name, role, password_hash, created_at
FROM users
WHERE handle = $1 OR email = $1
LIMIT 1;

-- name: GetUserByID :one
SELECT id, handle, email, display_name, role, created_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3);

-- name: GetSessionUser :one
SELECT u.id, u.handle, u.email, u.display_name, u.role
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > NOW()
LIMIT 1;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE token_hash = $1;

-- name: UpdateUserRole :exec
UPDATE users
SET role = $2
WHERE handle = $1 OR email = $1;
