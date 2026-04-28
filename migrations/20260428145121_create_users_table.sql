-- +goose Up
CREATE TYPE user_status_enum AS ENUM ('pending', 'active', 'suspended');

CREATE TABLE users(
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY NOT NULL,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    first_name varchar(50) NOT NULL,
    last_name varchar(50) NOT NULL,
    email text UNIQUE NOT NULL,
    status user_status_enum NOT NULL DEFAULT 'pending'
);

-- +goose Down
DROP TABLE users;
DROP TYPE user_status_enum;
