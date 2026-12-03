-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, created_at)
VALUES (gen_random_uuid(), $1, $2, NOW())
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: SetUserAPIKeyHash :exec
UPDATE users
SET api_key_hash = $2
WHERE id = $1;

-- name: GetUserIDByAPIKeyHash :one
SELECT id
FROM users
WHERE api_key_hash = $1;