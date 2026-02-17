-- +goose Up
-- +goose StatementBegin
ALTER TABLE proxies ADD COLUMN documentation_url VARCHAR
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
