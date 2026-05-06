-- +goose Up
-- +goose StatementBegin
CREATE INDEX idx_matters_path_status_updated ON matters (path_status, updated);
CREATE INDEX idx_matters_status_updated ON matters (path_status, structure_status, updated);
CREATE INDEX idx_intakes_path_status_updated ON intakes (path_status, updated);
CREATE INDEX idx_intakes_status_updated ON intakes (path_status, structure_status, updated);
CREATE INDEX idx_clients_status_updated ON clients (status, updated);
CREATE INDEX idx_files_status_updated ON files (status, updated);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_matters_path_status_updated;
DROP INDEX idx_matters_status_updated;
DROP INDEX idx_intakes_path_status_updated;
DROP INDEX idx_intakes_status_updated;
DROP INDEX idx_clients_status_updated;
DROP INDEX idx_files_status_updated;
-- +goose StatementEnd
