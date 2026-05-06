-- +goose Up
-- +goose StatementBegin
ALTER TABLE clients ADD COLUMN updated TIMESTAMP DEFAULT NOW();
ALTER TABLE matters ADD COLUMN updated TIMESTAMP DEFAULT NOW();
ALTER TABLE intakes ADD COLUMN updated TIMESTAMP DEFAULT NOW();
ALTER TABLE files ADD COLUMN updated TIMESTAMP DEFAULT NOW();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE clients DROP COLUMN updated;
ALTER TABLE matters DROP COLUMN updated;
ALTER TABLE intakes DROP COLUMN updated;
ALTER TABLE files DROP COLUMN updated;
-- +goose StatementEnd
