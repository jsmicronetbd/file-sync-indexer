-- +goose Up
-- +goose StatementBegin
ALTER TABLE matters ADD COLUMN path_actual TEXT DEFAULT NULL;
ALTER TABLE matters ADD COLUMN structure TEXT DEFAULT NULL;
ALTER TABLE intakes ADD COLUMN path_actual TEXT DEFAULT NULL;
ALTER TABLE intakes ADD COLUMN structure TEXT DEFAULT NULL;
ALTER TABLE files ADD COLUMN name_actual VARCHAR(255) DEFAULT NULL;
ALTER TABLE files ADD COLUMN path_actual TEXT DEFAULT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE files DROP COLUMN name_actual;
ALTER TABLE files DROP COLUMN path_actual;
ALTER TABLE intakes DROP COLUMN structure;
ALTER TABLE intakes DROP COLUMN path_actual;
ALTER TABLE matters DROP COLUMN structure;
ALTER TABLE matters DROP COLUMN path_actual;
-- +goose StatementEnd
