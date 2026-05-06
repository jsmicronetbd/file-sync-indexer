-- +goose Up
-- +goose StatementBegin
CREATE TABLE vars (
    key VARCHAR(255) PRIMARY KEY,
    val TEXT
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE vars;
-- +goose StatementEnd
