-- name: CreateWebhookEvent :one
INSERT INTO webhook_events (provider, event_id, event_type, payload_hash)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetWebhookEventByEventID :one
SELECT * FROM webhook_events WHERE event_id = $1;

-- name: IsWebhookProcessed :one
SELECT EXISTS(SELECT 1 FROM webhook_events WHERE event_id = $1);