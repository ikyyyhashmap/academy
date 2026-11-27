-- name: UpsertLabSession :exec
INSERT INTO lab_sessions (id, user_id, unit_slug, worker_node, status, target_ip, ttl_expires_at, state_json)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO UPDATE SET
    status = EXCLUDED.status,
    target_ip = EXCLUDED.target_ip,
    ttl_expires_at = EXCLUDED.ttl_expires_at,
    state_json = EXCLUDED.state_json;

-- name: GetLabSession :one
SELECT id, user_id, unit_slug, worker_node, status, target_ip, ttl_expires_at, state_json, created_at
FROM lab_sessions
WHERE user_id = $1 AND unit_slug = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: ListRunningLabSessions :many
SELECT ls.id, ls.user_id, u.handle, u.display_name, ls.unit_slug, ls.worker_node, ls.status, ls.target_ip, ls.ttl_expires_at
FROM lab_sessions ls
JOIN users u ON u.id = ls.user_id
WHERE ls.status IN ('booting', 'running')
ORDER BY ls.created_at DESC;

-- name: UpdateLabSessionStatus :exec
UPDATE lab_sessions
SET status = $2
WHERE id = $1;

-- name: ExtendLabSessionTTL :exec
UPDATE lab_sessions
SET ttl_expires_at = ttl_expires_at + make_interval(secs => $2)
WHERE id = $1 AND status = 'running';
