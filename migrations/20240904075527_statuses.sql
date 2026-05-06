-- +goose Up
-- +goose StatementBegin
ALTER TABLE matters RENAME COLUMN status TO path_status;
ALTER TABLE matters ADD COLUMN structure_status INT NOT NULL DEFAULT 0;
ALTER TABLE intakes RENAME COLUMN status TO path_status;
ALTER TABLE intakes ADD COLUMN structure_status INT NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE matters RENAME COLUMN path_status TO status;
ALTER TABLE matters DROP COLUMN structure_status;
ALTER TABLE intakes RENAME COLUMN path_status TO status;
ALTER TABLE intakes DROP COLUMN structure_status;
-- +goose StatementEnd
