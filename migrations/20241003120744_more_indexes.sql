-- +goose Up
-- +goose StatementBegin
CREATE INDEX idx_files_updated ON files (updated);
CREATE INDEX idx_files_matter_id_updated ON files (matter_id, updated);
CREATE INDEX idx_files_status_matter_id ON files (status, matter_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_files_updated;
DROP INDEX idx_files_matter_id_updated;
DROP INDEX idx_files_status_matter_id;
-- +goose StatementEnd
