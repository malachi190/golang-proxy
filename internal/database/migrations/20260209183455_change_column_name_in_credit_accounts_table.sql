-- +goose Up
-- +goose StatementBegin
ALTER TABLE credit_accounts
RENAME COLUMN balance_kobo TO credit_balance;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
