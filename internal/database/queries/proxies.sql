-- name: CreateProxy :one
INSERT INTO proxies (owner_id, name, target_url, cost_per_request_kobo, rate_limit_rps, documentation_url)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetProxyByID :one
SELECT * FROM proxies WHERE id = $1;

-- name: GetProxiesByOwner :many
SELECT * FROM proxies WHERE owner_id = $1 ORDER BY created_at DESC;

-- name: UpdateProxy :one
UPDATE proxies 
SET name = $2, target_url = $3, cost_per_request_kobo = $4, rate_limit_rps = $5, is_active = $6, documentation_url = $7, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteProxy :exec
DELETE FROM proxies WHERE id = $1;

-- name: GetActiveProxyByID :one
SELECT * FROM proxies WHERE id = $1 AND is_active = true;

