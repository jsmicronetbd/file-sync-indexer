-- +goose Up
-- +goose StatementBegin
ALTER TABLE files ALTER COLUMN size TYPE BIGINT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
