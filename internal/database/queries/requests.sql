-- name: CreateRequestLog :one
INSERT INTO request_logs (proxy_id, api_key_id, credits_deducted_kobo, request_method, request_path, response_status, duration_ms, ip_address)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetRequestLogsByProxy :many
SELECT * FROM request_logs 
WHERE proxy_id = $1 
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetRequestLogsByAPIKey :many
SELECT * FROM request_logs 
WHERE api_key_id = $1 
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetRequestCountByProxy :one
SELECT COUNT(*) FROM request_logs WHERE proxy_id = $1;

-- name: GetTotalCreditsDeductedByProxy :one
SELECT COALESCE(SUM(credits_deducted_kobo), 0) FROM request_logs WHERE proxy_id = $1;