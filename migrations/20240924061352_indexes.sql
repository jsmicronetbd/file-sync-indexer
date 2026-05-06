-- +goose Up
-- +goose StatementBegin
CREATE INDEX idx_matters_client_id ON matters (client_id);
CREATE INDEX idx_matters_party_id ON matters (party_id);
CREATE INDEX idx_matters_path_status ON matters (path_status);
CREATE INDEX idx_matters_structure_status ON matters (structure_status);

CREATE INDEX idx_intakes_client_id ON intakes (client_id);
CREATE INDEX idx_intakes_party_id ON intakes (party_id);
CREATE INDEX idx_intakes_matter_id ON intakes (matter_id);
CREATE INDEX idx_intakes_path_status ON intakes (path_status);
CREATE INDEX idx_intakes_structure_status ON intakes (structure_status);

CREATE INDEX idx_files_status ON files (status);
CREATE INDEX idx_files_intake_id ON files (intake_id);
CREATE INDEX idx_files_matter_id ON files (matter_id);

CREATE INDEX idx_clients_status ON clients (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_matters_client_id;
DROP INDEX idx_matters_party_id;
DROP INDEX idx_matters_path_status;
DROP INDEX idx_matters_structure_status;

DROP INDEX idx_intakes_client_id;
DROP INDEX idx_intakes_party_id;
DROP INDEX idx_intakes_matter_id;
DROP INDEX idx_intakes_path_status;
DROP INDEX idx_intakes_structure_status;

DROP INDEX idx_files_status;
DROP INDEX idx_files_intake_id;
DROP INDEX idx_files_matter_id;

DROP INDEX idx_clients_status;
-- +goose StatementEnd
