-- +goose Up
CREATE TABLE IF NOT EXISTS users (
    id uuid PRIMARY KEY NOT NULL,
    created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    name text NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE users;
