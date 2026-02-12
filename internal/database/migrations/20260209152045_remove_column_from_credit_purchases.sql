-- +goose Up
-- +goose StatementBegin
ALTER TABLE credit_purchases DROP COLUMN IF EXISTS credits_granted_kobo;
ALTER TABLE credit_purchases ADD COLUMN credits_granted INTEGER NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
