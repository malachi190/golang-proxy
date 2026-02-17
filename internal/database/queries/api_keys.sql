-- name: CreateAPIKey :one
INSERT INTO api_keys (proxy_id, key_hash, key_prefix, name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetAPIKeyByHash :one
SELECT * FROM api_keys WHERE key_hash = $1;

-- name: GetAPIKeysByProxy :many
SELECT * FROM api_keys WHERE proxy_id = $1 ORDER BY created_at DESC;

-- name: GetAPIKeyByPrefix :one
SELECT 
    ak.*,
    p.target_url,
    p.cost_per_request_kobo,
    p.rate_limit_rps,
    p.owner_id
FROM api_keys ak
JOIN proxies p ON ak.proxy_id = p.id
WHERE ak.key_prefix = $1 
AND ak.is_active = true 
AND p.is_active = true;

-- name: RevokeAPIKey :exec
UPDATE api_keys SET is_active = false WHERE id = $1;

-- name: UpdateAPIKeyLastUsed :exec
UPDATE api_keys SET last_used_at = NOW() WHERE id = $1;

-- name: GetActiveAPIKeyByHash :one
SELECT 
    ak.*,
    p.target_url,
    p.cost_per_request_kobo,
    p.rate_limit_rps,
    p.owner_id
FROM api_keys ak
JOIN proxies p ON ak.proxy_id = p.id
WHERE ak.key_hash = $1 
AND ak.is_active = true 
AND p.is_active = true;

