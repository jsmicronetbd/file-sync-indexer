-- +goose Up
-- +goose StatementBegin
CREATE TABLE clients (
    pid INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    id VARCHAR(255) NOT NULL CONSTRAINT clients_id_unique UNIQUE,
    name VARCHAR(255) DEFAULT NULL,
    first_name VARCHAR(255) DEFAULT NULL,
    last_name VARCHAR(255) DEFAULT NULL,
    status INT NOT NULL DEFAULT 0
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE clients;
-- +goose StatementEnd
