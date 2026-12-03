-- +goose Up
TRUNCATE TABLE links, users;

ALTER TABLE links DROP COLUMN machine_key;

ALTER TABLE users
    DROP COLUMN machine_key,
    ADD COLUMN id UUID PRIMARY KEY,
    ADD COLUMN email VARCHAR(255) NOT NULL UNIQUE,
    ADD COLUMN password_hash TEXT NOT NULL;

ALTER TABLE links
    ADD COLUMN user_id UUID REFERENCES users(id) ON DELETE CASCADE;

-- +goose Down
TRUNCATE TABLE links, users;

ALTER TABLE links DROP COLUMN user_id;

ALTER TABLE users
    DROP COLUMN password_hash,
    DROP COLUMN email,
    DROP COLUMN id,
    ADD COLUMN machine_key VARCHAR(100) PRIMARY KEY NOT NULL;

ALTER TABLE links
    ADD COLUMN machine_key VARCHAR(100) NOT NULL REFERENCES users(machine_key) ON DELETE CASCADE;
