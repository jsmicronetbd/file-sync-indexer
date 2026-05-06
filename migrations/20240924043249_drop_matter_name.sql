-- +goose Up
-- +goose StatementBegin
ALTER TABLE intakes DROP COLUMN matter_name;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- not restoring the field, it was never used
-- +goose StatementEnd
