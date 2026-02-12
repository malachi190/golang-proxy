-- name: CreateCreditAccount :one
INSERT INTO credit_accounts (user_id, credit_balance)
VALUES ($1, 0)
RETURNING *;

-- name: GetCreditAccountByUserID :one
SELECT * FROM credit_accounts WHERE user_id = $1;

-- name: GetCreditAccountForUpdate :one
SELECT * FROM credit_accounts WHERE id = $1 FOR UPDATE;

-- name: UpdateCreditBalance :exec
UPDATE credit_accounts 
SET credit_balance = credit_balance + $2, version = version + 1, updated_at = NOW()
WHERE id = $1 AND version = $3;

-- name: CreateTransaction :one
INSERT INTO transactions (account_id, amount_kobo, entry_type, reference_id, description)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetTransactionsByAccount :many
SELECT * FROM transactions 
WHERE account_id = $1 
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetTransactionByReference :one
SELECT * FROM transactions WHERE reference_id = $1;

-- name: CreateCreditPurchase :one
INSERT INTO credit_purchases (account_id, stripe_checkout_session_id, amount_paid_kobo, credits_granted)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCreditPurchaseBySessionID :one
SELECT * FROM credit_purchases WHERE stripe_checkout_session_id = $1;

-- name: CompleteCreditPurchase :exec
UPDATE credit_purchases 
SET status = 'completed', completed_at = NOW(), stripe_payment_intent_id = $2
WHERE id = $1;

-- name: FailCreditPurchase :exec
UPDATE credit_purchases 
SET status = 'failed'
WHERE id = $1;