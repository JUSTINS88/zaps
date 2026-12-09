-- +goose Up
ALTER TABLE links
ADD COLUMN expiration_time timestamp NULL;

-- +goose Down
ALTER TABLE links
DROP COLUMN expiration_time;