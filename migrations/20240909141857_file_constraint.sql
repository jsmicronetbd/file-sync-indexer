-- +goose Up
-- +goose StatementBegin
ALTER TABLE files DROP CONSTRAINT files_vid_unique;
ALTER TABLE files ADD CONSTRAINT files_id_vid_unique UNIQUE(id, vid);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
