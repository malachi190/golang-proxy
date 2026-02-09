-- +goose Up
-- +goose StatementBegin
ALTER TABLE request_logs
RENAME COLUMN credits_deducted_cents TO credits_deducted_kobo;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
