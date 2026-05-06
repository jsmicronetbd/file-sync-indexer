-- +goose Up
-- +goose StatementBegin
ALTER TABLE files DROP CONSTRAINT files_id_unique;
ALTER TABLE files DROP CONSTRAINT files_name_unique;
ALTER TABLE files DROP CONSTRAINT files_path_unique;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
