-- +goose Up
-- +goose StatementBegin
ALTER TABLE matters ADD COLUMN case_type VARCHAR(255) DEFAULT NULL;
ALTER TABLE matters ADD COLUMN client_id VARCHAR(255) DEFAULT NULL;
ALTER TABLE matters ADD COLUMN party_id VARCHAR(255) DEFAULT NULL;

ALTER TABLE intakes ADD COLUMN case_type VARCHAR(255) DEFAULT NULL;
ALTER TABLE intakes ADD COLUMN client_id VARCHAR(255) DEFAULT NULL;
ALTER TABLE intakes ADD COLUMN party_id VARCHAR(255) DEFAULT NULL;

ALTER TABLE intakes ADD COLUMN matter_id VARCHAR(255) DEFAULT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE matters DROP COLUMN case_type;
ALTER TABLE matters DROP COLUMN client_id;
ALTER TABLE matters DROP COLUMN party_id;
ALTER TABLE intakes DROP COLUMN case_type;
ALTER TABLE intakes DROP COLUMN client_id;
ALTER TABLE intakes DROP COLUMN party_id;
ALTER TABLE intakes DROP COLUMN matter_id;

-- +goose StatementEnd
