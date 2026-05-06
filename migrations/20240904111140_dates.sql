-- +goose Up
-- +goose StatementBegin
TRUNCATE TABLE vars;
INSERT INTO vars(key, val) VALUES
    ('matter_last_poll', '2020-01-01 00:00:00'),
    ('intake_last_poll', '2020-01-01 00:00:00'),
    ('folder_last_poll', '2020-01-01 00:00:00'),
    ('file_last_poll', '2020-01-01 00:00:00');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
