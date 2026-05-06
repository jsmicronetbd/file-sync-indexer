-- +goose Up
-- +goose StatementBegin
ALTER TABLE files
    ADD COLUMN matter_id VARCHAR(255) DEFAULT NULL;

ALTER TABLE files
    ADD COLUMN intake_id VARCHAR(255) DEFAULT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE files DROP COLUMN matter_id;
ALTER TABLE files DROP COLUMN intake_id;
-- +goose StatementEnd
