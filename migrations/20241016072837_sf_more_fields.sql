-- +goose Up
-- +goose StatementBegin
ALTER TABLE matters ADD COLUMN status_text VARCHAR(255) DEFAULT '';
ALTER TABLE intakes ADD COLUMN status_text VARCHAR(255) DEFAULT '';
ALTER TABLE files ADD COLUMN size INT DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE matters DROP COLUMN status_text;
ALTER TABLE intakes DROP COLUMN status_text;
ALTER TABLE files DROP COLUMN size;
-- +goose StatementEnd
