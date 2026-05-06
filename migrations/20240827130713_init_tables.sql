-- +goose Up
-- +goose StatementBegin
CREATE TABLE matters (
    pid INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    id VARCHAR(255) NOT NULL CONSTRAINT matters_id_unique UNIQUE,
    name VARCHAR(255) NOT NULL CONSTRAINT matters_name_unique UNIQUE,
    path TEXT NOT NULL CONSTRAINT matters_path_unique UNIQUE,
    status INT NOT NULL DEFAULT 0
);

CREATE TABLE intakes (
    pid INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    id VARCHAR(255) NOT NULL CONSTRAINT intakes_id_unique UNIQUE,
    name VARCHAR(255) NOT NULL CONSTRAINT intakes_name_unique UNIQUE,
    path TEXT NOT NULL CONSTRAINT intakes_path_unique UNIQUE,
    status INT NOT NULL DEFAULT 0,
    matter_name VARCHAR(255) DEFAULT NULL,
    CONSTRAINT fk_intakes_matters
        FOREIGN KEY(matter_name)
            REFERENCES matters(name)
            ON DELETE CASCADE
);

CREATE TABLE files (
    pid INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    id VARCHAR(255) NOT NULL CONSTRAINT files_id_unique UNIQUE,
    vid VARCHAR(255) NOT NULL CONSTRAINT files_vid_unique UNIQUE,
    name VARCHAR(255) NOT NULL CONSTRAINT files_name_unique UNIQUE,
    path TEXT NOT NULL CONSTRAINT files_path_unique UNIQUE,
    status INT NOT NULL DEFAULT 0
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE files;
DROP TABLE intakes;
DROP TABLE matters;
-- +goose StatementEnd
