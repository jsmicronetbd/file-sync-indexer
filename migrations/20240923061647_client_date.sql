-- +goose Up
-- +goose StatementBegin
INSERT INTO vars(key, val) VALUES ('client_last_poll', '2024-08-29 00:00:00');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM vars WHERE key = 'client_last_poll';
-- +goose StatementEnd
